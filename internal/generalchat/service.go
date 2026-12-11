package generalchat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"logbook/internal/ai"
	"logbook/internal/chatmemory"
	"logbook/internal/ml/socratic"
	"logbook/internal/rag"
	"logbook/internal/steer"
	"logbook/internal/workspace"
)

const (
	prepromptSettingKey = "chat.preprompt"
	noSourcesDocument   = "No indexed sources were retrieved for this question."
	noWordsDocument     = "No notes were searched: the latest message has no words."
	requestTimeout      = 4 * time.Minute
	// shortFollowUpRunes: a latest message shorter than this ("explica melhor
	// isso", "sim") is searched together with the earlier user messages and
	// the latest assistant reply, so the follow-up retrieves the notes of the
	// question or offer it refers to.
	shortFollowUpRunes = 40
	// notesBudgetRunes caps the retrieved notes sent with one message: the
	// default eight chunks of up to rag.MaxChunkRunes plus their titles. Notes
	// are rebuilt for each send and never stored as history, so they never
	// count toward compaction (chatmemory sizes history per window); past the
	// budget the lowest-ranked chunks are dropped (and the last one cut)
	// instead.
	notesBudgetRunes = rag.DefaultRetrieveLimit*rag.MaxChunkRunes + 400
	// followUpTurns caps the earlier user messages a short follow-up is
	// searched with.
	followUpTurns = 3
	// noteHeadingRunes is the room "Note 12: " takes in the document.
	noteHeadingRunes = 9

	// Relevance filter for retrieved chunks (cosine scores of prefixed
	// nomic-embed-text, see rag.IndexModelKey). Hits under minNoteScore, or
	// weaker than the top hit by more than noteScoreMargin, are neither sent
	// nor cited. Set from a calibration on prefixed nomic-embed-text with
	// Portuguese study notes: relevant pairs scored 0.57-0.79, small talk at
	// most 0.49, off-topic questions up to 0.65 (they overlap relevant hits,
	// so the prompt also tells the model to ignore unrelated notes). At
	// 0.60/0.10 two of 22 relevant chunks were lost (each the weaker chunk
	// of its note), no small-talk hit and 11 of 48 off-topic hits were kept.
	minNoteScore    = 0.60
	noteScoreMargin = 0.10
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type JobStarter interface {
	Start(operation, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error)
}

type Service struct {
	workspaces workspaceProvider
	retriever  Retriever
	completer  Completer
	logger     *slog.Logger
	emit       func(event string, payload any)
	jobs       JobStarter
	running    atomic.Bool
	runs       steer.Registry
	// contextWindow returns the num_ctx the completer sends for a model, so
	// history can grow with it. nil means ai.MinContextTokens.
	contextWindow func(modelID string) int
	// summaryModel chooses which model compacts long history when a turn runs
	// on modelID (so specialized models like the Socratic model are never asked
	// to write a memory summary). nil uses modelID.
	summaryModel func(modelID string) string
}

func NewService(workspaces workspaceProvider, retriever Retriever, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		retriever:  retriever,
		completer:  completer,
		logger:     logger,
	}
}

func (s *Service) SetEmit(emit func(event string, payload any)) {
	s.emit = emit
}

func (s *Service) SetJobStarter(jobs JobStarter) {
	s.jobs = jobs
}

// SetContextWindow tells the service which context window each model gets.
func (s *Service) SetContextWindow(tokens func(modelID string) int) {
	s.contextWindow = tokens
}

func (s *Service) contextTokens(modelID string) int {
	if s.contextWindow == nil {
		return ai.MinContextTokens
	}
	return s.contextWindow(modelID)
}

// SetSummaryModel chooses which model compacts chat history for a turn on modelID.
func (s *Service) SetSummaryModel(fn func(modelID string) string) {
	s.summaryModel = fn
}

func (s *Service) summaryModelFor(modelID string) string {
	if s.summaryModel == nil {
		return modelID
	}
	return s.summaryModel(modelID)
}

func (s *Service) Send(ctx context.Context, modelID, mode, message string) (Message, error) {
	return s.send(ctx, "", modelID, mode, message, steer.Continuation{}, nil)
}

func (s *Service) failSend(jobID, message string, err error) (Message, error) {
	s.emitEvent(EventError, ErrorPayload{JobID: jobID, Message: message})
	return Message{}, err
}

func (s *Service) send(ctx context.Context, jobID, modelID, mode, message string, cont steer.Continuation, run *steer.Run) (Message, error) {
	if _, ok := stylePrefix(mode); !ok {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "unknown mode")
		}
		return s.failSend(jobID, "general chat send failed", ErrUnknownMode)
	}

	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "unknown model")
		}
		return s.failSend(jobID, "general chat send failed", err)
	}

	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "empty message")
		}
		return s.failSend(jobID, "general chat send failed", ErrEmptyMessage)
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}
	repo := newRepository(current.DB())

	preprompt, err := repo.getPreprompt()
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}
	prompt := trimmed
	if cont.Instruction != "" {
		prompt = cont.Instruction
	}
	system, ok := systemInstructions(mode)
	if !ok {
		return s.failSend(jobID, "general chat send failed", ErrUnknownMode)
	}
	if s.completer == nil {
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("completer not configured"))
	}
	if s.logger != nil {
		s.logger.Info("general chat send started", "model", modelID)
	}

	memory := chatmemory.Memory{Completer: s.completer, Logger: s.logger, Name: "general chat"}
	recall, err := memory.Recall(ctx, repo, s.summaryModelFor(modelID), s.contextTokens(modelID))
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}
	history := recall.History

	// Small talk ("kkkk", "valeu") goes through retrieval and scores under
	// minNoteScore, so it gets no notes; only a message without words
	// (emoji or punctuation) is not searched at all. Short follow-ups only
	// expand with earlier turns when the previous reply actually cited notes,
	// so uncited greetings ("oi" -> "Oi. Como você está hoje?" -> "io") do not
	// inflate embedding scores into pulling unrelated notes.
	var hits []rag.Hit
	document := noWordsDocument
	if hasWords(trimmed) {
		hasCited := false
		if recall.ThreadID > 0 {
			hasCited, err = repo.lastAssistantHadCitations(recall.ThreadID)
			if err != nil {
				return s.failSend(jobID, "general chat retrieve failed", err)
			}
		}
		expandFollowUp := hasCited || len([]rune(strings.TrimSpace(recall.LastReply))) >= shortFollowUpRunes
		if expandFollowUp || wordCharCount(trimmed) >= 2 {
			query := trimmed
			if expandFollowUp {
				query = retrievalQuery(trimmed, history, recall.LastReply)
			}
			hits, err = s.retrieveHits(ctx, query)
			if err != nil {
				if s.logger != nil {
					s.logger.Error("general chat retrieve failed", "model", modelID, "err", err)
				}
				return s.failSend(jobID, "general chat retrieve failed", err)
			}
			hits = fitNotes(relevantHits(hits), notesBudgetRunes)
		}
		document = buildDocument(hits)
	}

	reply, err := s.completer.Converse(ctx, modelID, ai.Conversation{
		History:       history,
		System:        system,
		Preferences:   strings.TrimSpace(preprompt),
		Summary:       recall.Summary,
		Document:      cont.Document(document),
		Message:       prompt,
		RepeatPenalty: socratic.RepeatPenaltyFor(modelID),
	}, run.OnDelta())
	if run.Steered() {
		ctx = context.WithoutCancel(ctx)
		reply, err = steer.Superseded(run.Partial()), nil
	}
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat send failed", "model", modelID, "err", err)
		}
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("general chat send: %w", err))
	}
	if err := ctx.Err(); err != nil {
		return s.failSend(jobID, "general chat send canceled", err)
	}

	citations := citationsFromHits(hits)
	assistant, err := repo.persistTurn(ctx, recall.ThreadID, mode, trimmed, reply, citations)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat persist failed", "model", modelID)
		}
		return s.failSend(jobID, "general chat persist failed", err)
	}

	if s.logger != nil {
		s.logger.Info("general chat send finished", "model", modelID)
	}

	for _, token := range chunkReply(reply) {
		s.emitEvent(EventToken, TokenPayload{
			ThreadID:  assistant.ThreadID,
			MessageID: assistant.ID,
			JobID:     jobID,
			Token:     token,
		})
	}
	s.emitEvent(EventDone, DonePayload{
		ThreadID:  assistant.ThreadID,
		MessageID: assistant.ID,
		JobID:     jobID,
	})
	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, modelID, mode, message string) (string, error) {
	return s.startSend(ctx, modelID, mode, message, steer.Continuation{})
}

func (s *Service) StartSteer(ctx context.Context, jobID, modelID, mode, message string) (string, error) {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return "", ErrEmptyMessage
	}
	cont, _ := s.runs.Interrupt(jobID, trimmed)
	return s.startSend(ctx, modelID, mode, message, cont)
}

func (s *Service) startSend(ctx context.Context, modelID, mode, message string, cont steer.Continuation) (string, error) {
	if s.jobs == nil {
		return "", errors.New("general chat job starter is not configured")
	}
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	if !s.running.CompareAndSwap(false, true) {
		return "", ErrSendInProgress
	}
	// Operations owns the lifetime so workspace close and app shutdown cancel the request.
	_ = ctx
	idCh := make(chan string, 1)
	id, err := s.jobs.Start("chat", "general", func(jobCtx context.Context, _ func(int, int, string)) (string, error) {
		// startSend always delivers the ID after registering the run.
		jobID := <-idCh
		defer s.runs.End(jobID)
		defer s.running.Store(false)
		run := s.runs.Get(jobID)
		timeoutCtx, cancelTimeout := context.WithTimeout(jobCtx, requestTimeout)
		defer cancelTimeout()
		requestCtx, cancel := run.Context(timeoutCtx)
		defer cancel()
		if err := jobCtx.Err(); err != nil {
			_, _ = s.failSend(jobID, "general chat send canceled", err)
			return "", errors.New("general chat send failed")
		}
		if _, err := s.send(requestCtx, jobID, modelID, mode, message, cont, run); err != nil {
			return "", errors.New("general chat send failed")
		}
		return "", nil
	})
	if err != nil {
		s.running.Store(false)
		return "", err
	}
	// Register before the ID reaches the UI so a steer cannot miss this run.
	s.runs.Begin(runKey, id, strings.TrimSpace(message))
	idCh <- id
	return id, nil
}

// runKey is the registry key of every general-chat reply: one runs at a time,
// always in the current conversation (switching is refused meanwhile).
const runKey = "general"

// RunningReply returns the reply still being generated, or an empty Pending,
// so the chat opened again shows it and Stop can cancel it.
func (s *Service) RunningReply() steer.Pending {
	return s.runs.Pending(runKey)
}

// NewConversation starts an empty conversation. Earlier conversations stay in
// the workspace but no longer show or reach the model.
func (s *Service) NewConversation() error {
	// Hold the send flag so a send cannot start while the current
	// conversation changes.
	if !s.running.CompareAndSwap(false, true) {
		return ErrSendInProgress
	}
	defer s.running.Store(false)
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).createThread()
}

// ListConversations returns the conversations that have messages, latest
// activity first, and the current one even while it is empty.
func (s *Service) ListConversations() ([]Conversation, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listConversations()
}

// OpenConversation makes an earlier conversation the current one: later
// sends continue its history and summary. Refused while a reply generates.
func (s *Service) OpenConversation(threadID int64) error {
	// Hold the send flag so a send cannot start while the current
	// conversation changes.
	if !s.running.CompareAndSwap(false, true) {
		return ErrSendInProgress
	}
	defer s.running.Store(false)
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).openConversation(threadID)
}

// SearchConversations returns the listed conversations whose title or
// messages contain the query, ignoring case and accents.
func (s *Service) SearchConversations(query string) ([]Conversation, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).searchConversations(query)
}

// RenameConversation sets the title of a conversation; an empty one restores
// the title taken from its first message.
func (s *Service) RenameConversation(threadID int64, title string) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).renameConversation(threadID, title)
}

// DeleteConversation removes a conversation for good. Refused while a reply
// generates, since the reply is stored in one of them.
func (s *Service) DeleteConversation(threadID int64) error {
	// Hold the send flag so a send cannot start while the current
	// conversation changes.
	if !s.running.CompareAndSwap(false, true) {
		return ErrSendInProgress
	}
	defer s.running.Store(false)
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).deleteConversation(context.Background(), threadID)
}

func (s *Service) ListMessages() ([]Message, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listMessages()
}

// retrievalQuery searches a short follow-up together with the earlier user
// messages it may refer to and with the reply it answers. It walks back
// through up to followUpTurns user messages and stops at the first one of at
// least shortFollowUpRunes, the question the follow-up is about, or once the
// joined text reaches shortFollowUpRunes. "tem ctz?" after "nenhuma delas?"
// still finds the question both refer to. lastReply, the whole latest
// assistant reply (history cuts long ones), goes just before the message:
// "sim" or "começa" accepts an offer that only that reply names. Its end is
// kept, where small models put the offer. A longer message is searched on its
// own.
func retrievalQuery(message string, history []ai.Turn, lastReply string) string {
	if len([]rune(message)) >= shortFollowUpRunes {
		return message
	}
	parts := []string{message}
	if reply := strings.TrimSpace(lastReply); reply != "" {
		parts = append([]string{tailRunes(reply, rag.MaxChunkRunes)}, parts...)
	}
	size := len([]rune(message))
	users := 0
	for i := len(history) - 1; i >= 0 && size < shortFollowUpRunes && users < followUpTurns; i-- {
		turn := history[i]
		if turn.Role != ai.RoleUser {
			continue
		}
		users++
		parts = append([]string{turn.Content}, parts...)
		runes := len([]rune(turn.Content))
		size += runes
		if runes >= shortFollowUpRunes {
			break
		}
	}
	return strings.Join(parts, "\n")
}

// tailRunes keeps the last limit runes of text.
func tailRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return strings.TrimSpace(string(runes[len(runes)-limit:]))
}

// hasWords reports whether the message has a letter or digit.
func hasWords(message string) bool {
	return strings.IndexFunc(message, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

// wordCharCount counts letters and digits in message, so single-character
// messages ("a") without a cited conversation do not run a standalone search.
func wordCharCount(message string) int {
	n := 0
	for _, r := range message {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// relevantHits keeps the hits at or above minNoteScore and within
// noteScoreMargin of the best one, in their ranked order.
func relevantHits(hits []rag.Hit) []rag.Hit {
	top := 0.0
	for _, hit := range hits {
		top = max(top, hit.Score)
	}
	var kept []rag.Hit
	for _, hit := range hits {
		if hit.Score >= minNoteScore && hit.Score >= top-noteScoreMargin {
			kept = append(kept, hit)
		}
	}
	return kept
}

func (s *Service) retrieveHits(ctx context.Context, query string) ([]rag.Hit, error) {
	if s.retriever == nil {
		return nil, nil
	}
	return s.retriever.Retrieve(ctx, query, rag.DefaultRetrieveLimit)
}

func (s *Service) emitEvent(event string, payload any) {
	if s.emit != nil {
		s.emit(event, payload)
	}
	if s.logger != nil {
		s.logger.Info("general chat event", "event", event)
	}
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fmt.Errorf("workspace not open")
	}
	return current, nil
}

// fitNotes keeps the highest-ranked hits whose titles and text fit the budget,
// cutting the first one that does not fit; the rest are dropped.
func fitNotes(hits []rag.Hit, budget int) []rag.Hit {
	out := make([]rag.Hit, 0, len(hits))
	used := 0
	for _, hit := range hits {
		// noteHeadingRunes covers the "Note N: " heading of buildDocument.
		size := noteHeadingRunes + len([]rune(strings.TrimSpace(hit.Title))) + len([]rune(hit.Text)) + 2
		if used+size > budget {
			room := budget - used - noteHeadingRunes - len([]rune(strings.TrimSpace(hit.Title))) - 3
			if room > 0 {
				hit.Text = chatmemory.TruncateRunes(hit.Text, room)
				out = append(out, hit)
			}
			break
		}
		used += size
		out = append(out, hit)
	}
	return out
}

// buildDocument gives each source its own numbered block, "Note 1: title",
// with all of its chunks, so the model can tell unrelated notes apart.
func buildDocument(hits []rag.Hit) string {
	if len(hits) == 0 {
		return noSourcesDocument
	}
	type source struct {
		title  string
		chunks []string
	}
	var order []string
	sources := map[string]*source{}
	for _, hit := range hits {
		key := fmt.Sprintf("%s:%d", hit.SourceKind, hit.SourceID)
		if sources[key] == nil {
			order = append(order, key)
			sources[key] = &source{title: strings.TrimSpace(hit.Title)}
		}
		sources[key].chunks = append(sources[key].chunks, hit.Text)
	}
	var b strings.Builder
	for i, key := range order {
		if i > 0 {
			b.WriteString("\n\n")
		}
		src := sources[key]
		title := src.title
		if title == "" {
			title = "Untitled"
		}
		fmt.Fprintf(&b, "Note %d: %s\n", i+1, title)
		b.WriteString(strings.Join(src.chunks, "\n\n"))
	}
	return b.String()
}

func citationsFromHits(hits []rag.Hit) []Citation {
	if len(hits) == 0 {
		return nil
	}
	out := make([]Citation, 0, len(hits))
	for _, hit := range hits {
		out = append(out, Citation{
			SourceKind: hit.SourceKind,
			SourceID:   hit.SourceID,
			ChunkID:    hit.ChunkID,
			Title:      hit.Title,
		})
	}
	return out
}
