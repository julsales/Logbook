package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"logbook/internal/ai"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/rageval"
	"logbook/internal/rag"
)

const (
	enemQueriesPerArea = 10
	chatQueries        = 20
	// minChunkRunes keeps headings and one-line chunks out of the sample:
	// there is nothing to ask about them.
	minChunkRunes = 120
)

func init() {
	register("rag-queries", "write the RF08 query sets from the corpus: each query comes from the item that answers it", runRAGQueries)
}

// querySet is the sources one group of queries is written from, in sampling
// order, and how many queries the group needs.
type querySet struct {
	prefix, corpus string
	want           int
	style          rageval.Style
	items          []rageval.Item
}

func runRAGQueries(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("rag-queries", flag.ContinueOnError)
	wsPath := workspaceFlag(fs)
	out := fs.String("out", mlData("rag-queries"), "new output directory; never overwritten")
	model := fs.String("model", "qwen3:1.7b", "installed model that writes the queries; never downloaded")
	seed := fs.Int("seed", 1, "sampling seed: the same corpus and seed pick the same sources")
	enemOnly := fs.Bool("enem-only", false, "write only the ENEM set, with no chat corpus")
	chatOnly := fs.Bool("chat-only", false, "write only the chat set, keeping an ENEM set already written")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *enemOnly && *chatOnly {
		return errors.New("-enem-only and -chat-only exclude each other")
	}
	if err := ai.ValidateModelID(*model); err != nil {
		return err
	}
	if _, err := os.Stat(*out); err == nil {
		return errors.New("output directory must be new; previous evidence is never overwritten")
	}
	ws, err := openExperimentWorkspace(*wsPath)
	if err != nil {
		return err
	}
	defer ws.Close()
	client := newRAGEvalClient()
	client.OutputLanguage = func() (string, error) { return "pt", nil }
	ragService := rag.NewService(staticWorkspace{ws}, nil)
	ragService.SetEmbedder(client)
	questions, chunks, corpora, err := evaluationCorpora(enem.NewService(staticWorkspace{ws}, client, nil), ragService, !*enemOnly)
	if err != nil {
		return err
	}
	var sets []querySet
	if !*chatOnly {
		sets = enemQuerySets(questions, corpora["enem"], *seed)
	}
	if !*enemOnly {
		sets = append(sets, chatQuerySet(chunks, corpora["chat"], *seed))
	}
	// Checked before the model runs, so a corpus that is too small fails at once.
	for _, set := range sets {
		if len(set.items) < set.want {
			return fmt.Errorf("%s needs %d distinct sources, the corpus has %d", set.prefix, set.want, len(set.items))
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	generate := func(ctx context.Context, instructions, document string, schema map[string]any) (string, error) {
		requestCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return client.CompleteStructured(requestCtx, *model, instructions, document, schema)
	}
	var enemCases, chatCases []rageval.Case
	skipped := 0
	seen := map[string]bool{}
	for _, set := range sets {
		cases, passed, err := writeQueries(ctx, generate, set, *model, seen)
		if err != nil {
			return err
		}
		skipped += passed
		if set.prefix == "chat" {
			chatCases = cases
		} else {
			enemCases = append(enemCases, cases...)
		}
	}
	if err := newEvalDirectory(*out); err != nil {
		return err
	}
	if !*chatOnly {
		if err := writeEvalJSONL(filepath.Join(*out, "enem-queries.jsonl"), enemCases); err != nil {
			return err
		}
	}
	if !*enemOnly {
		if err := writeEvalJSONL(filepath.Join(*out, "chat-queries.jsonl"), chatCases); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(stdout, "Wrote %d ENEM and %d chat queries (model %s, seed %d, %d sources skipped).\n", len(enemCases), len(chatCases), *model, *seed, skipped)
	return err
}

func enemQuerySets(questions []enem.Question, fingerprint string, seed int) []querySet {
	var sets []querySet
	for _, area := range []enem.Area{enem.AreaNatureza, enem.AreaMatematica, enem.AreaHumanas, enem.AreaLinguagens} {
		var items []rageval.Item
		for _, q := range questions {
			if q.Area == area {
				items = append(items, rageval.Item{ID: q.ID, Text: q.Stem + "\n\n" + strings.Join(q.Alternatives, "\n")})
			}
		}
		sets = append(sets, querySet{prefix: string(area), corpus: fingerprint, want: enemQueriesPerArea, style: rageval.ENEMStyle, items: rageval.Order(items, seed)})
	}
	return sets
}

func chatQuerySet(chunks []rag.Hit, fingerprint string, seed int) querySet {
	var items []rageval.Item
	for _, chunk := range chunks {
		if utf8.RuneCountInString(strings.TrimSpace(chunk.Text)) >= minChunkRunes {
			group := chunk.SourceKind + ":" + strconv.FormatInt(chunk.SourceID, 10)
			items = append(items, rageval.Item{ID: chunkKey(chunk), Group: group, Text: chunk.Text})
		}
	}
	return querySet{prefix: "chat", corpus: fingerprint, want: chatQueries, style: rageval.ChatStyle, items: rageval.Order(items, seed)}
}

// writeQueries walks the sources in order until the set is full, passing over
// those the model cannot write a distinct query for.
func writeQueries(ctx context.Context, generate rageval.Generate, set querySet, model string, seen map[string]bool) ([]rageval.Case, int, error) {
	var cases []rageval.Case
	skipped := 0
	for _, item := range set.items {
		if len(cases) == set.want {
			break
		}
		query, err := rageval.GenerateQuery(ctx, generate, set.style, item.Text)
		if errors.Is(err, rageval.ErrUnusableQuery) || (err == nil && seen[query]) {
			skipped++
			continue
		}
		if err != nil {
			return nil, 0, errors.New("query generation failed; no query set written")
		}
		seen[query] = true
		cases = append(cases, rageval.Case{
			ID: fmt.Sprintf("%s-%02d", set.prefix, len(cases)+1), Query: query, Relevant: []string{item.ID},
			Corpus: set.corpus, DataKind: "synthetic", RelevanceBasis: rageval.DerivedFromSource, QueryModel: model,
		})
	}
	if len(cases) < set.want {
		return nil, 0, fmt.Errorf("%s: the model wrote only %d of %d usable queries; no query set written", set.prefix, len(cases), set.want)
	}
	return cases, skipped, nil
}
