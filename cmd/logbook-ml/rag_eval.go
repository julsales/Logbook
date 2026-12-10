package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/generalchat"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/rageval"
	"logbook/internal/rag"
)

const citationProtocol = "turn-reference-human-alignment-v2"

type ragEvalRun struct {
	ID                   string                  `json:"run_id"`
	Revision             string                  `json:"revision"`
	RanAt                string                  `json:"ran_at"`
	EmbedModel           string                  `json:"embedding_model"`
	ChatModel            string                  `json:"chat_model"`
	OutputLanguage       string                  `json:"output_language"`
	CorpusKind           string                  `json:"corpus_kind"`
	CitationProtocol     string                  `json:"citation_protocol"`
	Corpora              map[string]string       `json:"corpus_fingerprints"`
	CorpusSizes          map[string]int          `json:"corpus_sizes"`
	QueryFingerprint     string                  `json:"query_fingerprint"`
	PrepromptFingerprint string                  `json:"chat_preprompt_fingerprint"`
	ENEM                 rageval.RetrievalReport `json:"enem"`
	Chat                 rageval.RetrievalReport `json:"general_chat"`
	Answers              []rageval.Answer        `json:"answers"`
}

func (run ragEvalRun) fingerprint() string {
	run.ID = ""
	raw, _ := json.Marshal(run)
	return rageval.Fingerprint([]string{string(raw)})
}

func init() {
	register("rag-eval", "evaluate both retrieval corpora and prepare the two human rating sheets (RF08)", runRAGEval)
}

func chunkKey(hit rag.Hit) string {
	return hit.EvaluationKey
}
func chunkKeys(hits []rag.Hit) []string {
	ids := make([]string, 0, len(hits))
	for _, hit := range hits {
		ids = append(ids, chunkKey(hit))
	}
	return ids
}
func questionKeys(questions []enem.Question) []string {
	ids := make([]string, 0, len(questions))
	for _, q := range questions {
		ids = append(ids, q.ID)
	}
	return ids
}

type capturingRetriever struct {
	service *rag.Service
	hits    []rag.Hit
}

func (r *capturingRetriever) Retrieve(ctx context.Context, query string, limit int) ([]rag.Hit, error) {
	hits, err := r.service.Retrieve(ctx, query, limit)
	r.hits = hits
	return hits, err
}

func runRAGEval(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("rag-eval", flag.ContinueOnError)
	wsPath := workspaceFlag(fs)
	enemPath := fs.String("enem-queries", "docs/rag/enem-queries.template.jsonl", "labelled query JSONL (40 queries), from rag-queries or human review")
	chatPath := fs.String("chat-queries", "docs/rag/chat-queries.template.jsonl", "labelled query JSONL (20 queries), from rag-queries or human review")
	out := fs.String("out", mlData("rag-eval"), "new output directory; never overwritten")
	prepare := fs.Bool("prepare", false, "export corpus inventory and unjudged queries without calling the model")
	model := fs.String("model", "qwen3:1.7b", "installed chat model; never downloaded")
	revision := fs.String("revision", "", "tested Git commit for the experiment")
	corpusKind := fs.String("corpus-kind", "", "real, synthetic, or mixed")
	retrievalOnly := fs.Bool("retrieval-only", false, "measure Hit@8 and MRR only: no answers and no human sheets")
	enemOnly := fs.Bool("enem-only", false, "measure the ENEM retriever alone, with no chat corpus (needs -retrieval-only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	enemCases, err := readEvalJSONL[rageval.Case](*enemPath)
	if err != nil {
		return err
	}
	var chatCases []rageval.Case
	wantChat := 0
	if *enemOnly {
		if *prepare || !*retrievalOnly {
			return errors.New("-enem-only measures retrieval only: add -retrieval-only")
		}
	} else {
		wantChat = chatQueries
		if chatCases, err = readEvalJSONL[rageval.Case](*chatPath); err != nil {
			return err
		}
	}
	if len(enemCases) != 40 || len(chatCases) != wantChat {
		return errors.New("RF08 requires exactly 40 ENEM queries and 20 general-chat queries")
	}
	if !*prepare {
		if err := rageval.ValidateCases(enemCases); err != nil {
			return err
		}
		if !*enemOnly {
			if err := rageval.ValidateCases(chatCases); err != nil {
				return err
			}
		}
		if *revision == "" {
			return errors.New("-revision must identify the tested Git commit")
		}
		if *corpusKind != "real" && *corpusKind != "synthetic" && *corpusKind != "mixed" {
			return errors.New("-corpus-kind must mark real, synthetic, or mixed sources")
		}
		if !*retrievalOnly {
			if err := ai.ValidateModelID(*model); err != nil {
				return err
			}
		}
	}
	ws, err := openExperimentWorkspace(*wsPath)
	if err != nil {
		return err
	}
	defer ws.Close()
	provider := staticWorkspace{ws}
	client := newRAGEvalClient()
	enemService := enem.NewService(provider, client, nil)
	ragService := rag.NewService(provider, nil)
	ragService.SetEmbedder(client)
	questions, chunks, corpora, err := evaluationCorpora(enemService, ragService, !*enemOnly)
	if err != nil {
		return err
	}
	identities := map[int64]string{}
	for _, chunk := range chunks {
		identities[chunk.ChunkID] = chunkKey(chunk)
	}
	if *prepare {
		return prepareRAGAnnotation(*out, enemCases, chatCases, questions, chunks, corpora, stdout)
	}
	for _, group := range []struct {
		cases       []rageval.Case
		fingerprint string
	}{{enemCases, corpora["enem"]}, {chatCases, corpora["chat"]}} {
		for _, c := range group.cases {
			if c.Corpus != group.fingerprint {
				return errors.New("annotation corpus differs; human review required")
			}
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	run := ragEvalRun{Revision: *revision, RanAt: time.Now().UTC().Format(time.RFC3339), EmbedModel: ai.EmbedModel, CorpusKind: *corpusKind, Corpora: corpora, Answers: []rageval.Answer{}}
	run.CorpusSizes = map[string]int{"enem": len(questions)}
	if !*enemOnly {
		run.CorpusSizes["chat"] = len(chunks)
	}
	raw, _ := json.Marshal(struct{ ENEM, Chat []rageval.Case }{enemCases, chatCases})
	run.QueryFingerprint = rageval.Fingerprint([]string{string(raw)})
	// The chat configuration only changes the answers, so a retrieval-only run
	// records none of it.
	if !*retrievalOnly {
		if err := snapshotChatConfiguration(&run, ws.DB(), client, *model); err != nil {
			return err
		}
	}
	run.ENEM, err = rageval.Evaluate(ctx, enemCases, questionKeys(questions), func(ctx context.Context, query string) ([]string, error) {
		hits, err := enemService.RetrieveRanking(ctx, query, enem.Filter{})
		ids := make([]string, 0, len(hits))
		for _, hit := range hits {
			ids = append(ids, hit.Question.ID)
		}
		return ids, err
	})
	if err != nil {
		return err
	}
	if !*enemOnly {
		run.Chat, err = rageval.Evaluate(ctx, chatCases, chunkKeys(chunks), func(ctx context.Context, query string) ([]string, error) {
			hits, err := ragService.RetrieveRanking(ctx, query)
			if err != nil {
				return nil, err
			}
			return retrievedChunkKeys(hits, identities)
		})
		if err != nil {
			return err
		}
	}
	if !*retrievalOnly {
		run.Answers, err = generateRAGAnswers(ctx, provider, ragService, client, *model, chatCases, identities)
		if err != nil {
			return err
		}
	}
	run.ID = run.fingerprint()
	if err := newEvalDirectory(*out); err != nil {
		return err
	}
	if err := writeEvalJSON(filepath.Join(*out, "run.json"), run); err != nil {
		return err
	}
	if *retrievalOnly {
		chat := "not measured"
		if !*enemOnly {
			chat = fmt.Sprintf("Hit@8=%.4f MRR=%.4f", run.Chat.HitAt8, run.Chat.MRR)
		}
		_, err = fmt.Fprintf(stdout, "Run %s: ENEM Hit@8=%.4f MRR=%.4f; chat %s. Retrieval only.\n", run.ID, run.ENEM.HitAt8, run.ENEM.MRR, chat)
		return err
	}
	for _, rater := range []string{"rater-a", "rater-b"} {
		if err := writeJudgmentCSV(filepath.Join(*out, rater+".csv"), rageval.JudgmentTemplate(run.ID, rater, run.Answers)); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(stdout, "Run %s: ENEM Hit@8=%.4f MRR=%.4f; chat Hit@8=%.4f MRR=%.4f. Human judgment pending (%d answers).\n", run.ID, run.ENEM.HitAt8, run.ENEM.MRR, run.Chat.HitAt8, run.Chat.MRR, len(run.Answers))
	return err
}

// evaluationCorpora is the frozen inventory both query sets are labelled
// against, with the fingerprint of each corpus.
// Without needChat the chat corpus is left out: it is neither read nor
// fingerprinted.
func evaluationCorpora(enemService *enem.Service, ragService *rag.Service, needChat bool) ([]enem.Question, []rag.Hit, map[string]string, error) {
	questions, err := enemService.EvaluationCorpus()
	if err != nil {
		return nil, nil, nil, err
	}
	var chunks []rag.Hit
	if needChat {
		if chunks, err = ragService.EvaluationCorpus(); err != nil {
			return nil, nil, nil, err
		}
	}
	if len(questions) == 0 || (needChat && len(chunks) == 0) {
		return nil, nil, nil, errors.New("import, index and embed both experiment corpora before evaluation")
	}
	var questionContent []string
	for _, q := range questions {
		raw, _ := json.Marshal(q)
		questionContent = append(questionContent, string(raw))
	}
	corpora := map[string]string{"enem": rageval.Fingerprint(questionContent)}
	if needChat {
		corpora["chat"] = rageval.Fingerprint(chunkKeys(chunks))
	}
	return questions, chunks, corpora, nil
}

func snapshotChatConfiguration(run *ragEvalRun, db *sql.DB, client *ai.ChatClient, model string) error {
	run.ChatModel, run.CitationProtocol = model, citationProtocol
	// RF01 can be evaluated before #104 merges. When the language-aware client
	// is present, use its shared builder and freeze the preference for this run.
	if configured, ok := any(client).(interface{ ConfigureOutputLanguage(*sql.DB) (string, error) }); ok {
		language, err := configured.ConfigureOutputLanguage(db)
		if err != nil {
			return err
		}
		run.OutputLanguage = language
	}
	var preprompt string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key='chat.preprompt'`).Scan(&preprompt); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return errors.New("cannot snapshot chat configuration")
	}
	run.PrepromptFingerprint = rageval.Fingerprint([]string{preprompt})
	return nil
}

func retrievedChunkKeys(hits []rag.Hit, identities map[int64]string) ([]string, error) {
	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		key := identities[hit.ChunkID]
		if key == "" {
			return nil, errors.New("retrieved chunk is absent from the frozen corpus")
		}
		keys = append(keys, key)
	}
	return keys, nil
}

func generateRAGAnswers(ctx context.Context, provider staticWorkspace, ragService *rag.Service, client *ai.ChatClient, model string, cases []rageval.Case, identities map[int64]string) ([]rageval.Answer, error) {
	answers := make([]rageval.Answer, 0, len(cases))
	capture := &capturingRetriever{service: ragService}
	service := generalchat.NewService(provider, capture, chat.ChatClientAdapter{Client: client}, nil)
	for _, c := range cases {
		// Cases are independent questions; general chat would otherwise send the
		// earlier cases along as conversation history.
		if err := service.NewConversation(); err != nil {
			return nil, errors.New("answer generation failed; incomplete evaluation withheld")
		}
		requestCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		message, err := service.Send(requestCtx, model, generalchat.ModeAsk, c.Query)
		cancel()
		if err != nil {
			return nil, errors.New("answer generation failed; incomplete evaluation withheld")
		}
		answer := rageval.Answer{ID: c.ID, Query: c.Query, Body: message.Body, DataKind: "synthetic", Cited: []string{}, Sources: []rageval.Source{}}
		byChunk := map[int64]string{}
		keys, err := retrievedChunkKeys(capture.hits, identities)
		if err != nil {
			return nil, err
		}
		for i, hit := range capture.hits {
			id := keys[i]
			byChunk[hit.ChunkID] = id
			answer.Sources = append(answer.Sources, rageval.Source{ID: id, Title: hit.Title, Text: hit.Text})
		}
		for _, citation := range message.Citations {
			id, ok := byChunk[citation.ChunkID]
			if !ok {
				return nil, errors.New("citation references uncaptured context")
			}
			answer.Cited = append(answer.Cited, id)
		}
		answers = append(answers, answer)
	}
	return answers, nil
}

var newRAGEvalClient = func() *ai.ChatClient { return &ai.ChatClient{} }

func prepareRAGAnnotation(out string, enemCases, chatCases []rageval.Case, questions []enem.Question, chunks []rag.Hit, corpora map[string]string, stdout io.Writer) error {
	if err := newEvalDirectory(out); err != nil {
		return err
	}
	for i := range enemCases {
		enemCases[i].Corpus = corpora["enem"]
		enemCases[i].Relevant = nil
		enemCases[i].Reviewed = false
		enemCases[i].JudgedBy = ""
		enemCases[i].RelevanceBasis = ""
		enemCases[i].QueryModel = ""
	}
	for i := range chatCases {
		chatCases[i].Corpus = corpora["chat"]
		chatCases[i].Relevant = nil
		chatCases[i].Reviewed = false
		chatCases[i].JudgedBy = ""
		chatCases[i].RelevanceBasis = ""
		chatCases[i].QueryModel = ""
	}
	if err := writeEvalJSONL(filepath.Join(out, "enem-queries.jsonl"), enemCases); err != nil {
		return err
	}
	if err := writeEvalJSONL(filepath.Join(out, "chat-queries.jsonl"), chatCases); err != nil {
		return err
	}
	if err := writeEvalJSONL(filepath.Join(out, "enem-corpus.jsonl"), questions); err != nil {
		return err
	}
	sources := make([]rageval.Source, 0, len(chunks))
	for _, hit := range chunks {
		sources = append(sources, rageval.Source{ID: chunkKey(hit), Title: hit.Title, Text: hit.Text})
	}
	if err := writeEvalJSONL(filepath.Join(out, "chat-corpus.jsonl"), sources); err != nil {
		return err
	}
	if err := writeEvalJSON(filepath.Join(out, "corpora.json"), corpora); err != nil {
		return err
	}
	_, err := fmt.Fprintln(stdout, "Annotation inventory prepared. Queries are unjudged; no academic metrics were computed.")
	return err
}
