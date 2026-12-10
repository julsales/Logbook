package rageval

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Item is a corpus entry a query can be generated from. Items of one Group
// (the note a chunk came from) are only reused once every group was used.
type Item struct{ ID, Group, Text string }

// Order returns the sampling order of items for a seed, independent of the
// input order. Items that share their words with another item are dropped:
// the retriever cannot tell them apart, so neither is the right answer.
func Order(items []Item, seed int) []Item {
	repeated := map[string]int{}
	for _, item := range items {
		repeated[strings.Join(words(item.Text), " ")]++
	}
	rank := func(item Item) uint64 {
		hash := sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s", seed, item.ID)))
		return binary.BigEndian.Uint64(hash[:])
	}
	var unique []Item
	for _, item := range items {
		if repeated[strings.Join(words(item.Text), " ")] == 1 {
			unique = append(unique, item)
		}
	}
	sort.Slice(unique, func(i, j int) bool { return rank(unique[i]) < rank(unique[j]) })
	used := map[string]int{}
	round := make(map[string]int, len(unique))
	for _, item := range unique {
		if item.Group == "" {
			continue
		}
		round[item.ID] = used[item.Group]
		used[item.Group]++
	}
	sort.SliceStable(unique, func(i, j int) bool { return round[unique[i].ID] < round[unique[j].ID] })
	return unique
}

// Style says how a query is asked of the model and checked.
type Style struct {
	Instructions string
	Field        string // the JSON field the model fills
	Format       string // wraps the field into the query
	MaxWords     int
	// CopyWords is the shortest run of source words that counts as copying.
	CopyWords int
}

var ENEMStyle = Style{
	Instructions: "A nota abaixo é uma questão do ENEM. Escreva o assunto específico que um estudante diria estar estudando para chegar a essa questão: o conceito e o contexto, em no máximo 12 palavras, com palavras próprias. Não copie frases da nota, não cite as alternativas e não responda a questão. Devolva só o campo \"topic\", começando em minúscula.",
	Field:        "topic",
	Format:       "Estou estudando %s. Que questão do ENEM aborda esse conteúdo?",
	MaxWords:     16,
	CopyWords:    5,
}

var ChatStyle = Style{
	Instructions: "A nota abaixo é um trecho das anotações de um estudante. Escreva uma pergunta natural, de até 30 palavras, que o estudante faria e que esse trecho responde. Use palavras próprias, não copie frases da nota e não mencione \"o trecho\", \"o texto\" ou \"a nota\". Devolva só o campo \"question\".",
	Field:        "question",
	Format:       "%s",
	MaxWords:     35,
	CopyWords:    6,
}

// Generate asks the local model for one reply constrained by schema.
type Generate func(ctx context.Context, instructions, document string, schema map[string]any) (string, error)

// ErrUnusableQuery means the model answered, but never with a query that
// keeps the rules; the caller moves to another source.
var ErrUnusableQuery = errors.New("model produced no usable query for this source")

const queryAttempts = 3

// GenerateQuery writes one query about source. A failing model call is
// returned as it came, so the caller can stop.
func GenerateQuery(ctx context.Context, generate Generate, style Style, source string) (string, error) {
	schema := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{style.Field: map[string]any{"type": "string"}},
		"required":             []string{style.Field},
		"additionalProperties": false,
	}
	for attempt := 0; attempt < queryAttempts; attempt++ {
		reply, err := generate(ctx, style.Instructions, source, schema)
		if err != nil {
			return "", err
		}
		var fields map[string]string
		if json.Unmarshal([]byte(reply), &fields) != nil {
			continue
		}
		text := strings.Join(strings.Fields(fields[style.Field]), " ")
		if style.Format != "%s" {
			text = strings.TrimRight(text, ".!? ")
		}
		count := len(words(text))
		if count == 0 || count > style.MaxWords || copies(text, source, style.CopyWords) {
			continue
		}
		return fmt.Sprintf(style.Format, text), nil
	}
	return "", ErrUnusableQuery
}

func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

// copies reports whether text repeats run consecutive words of source, or is
// a shorter piece of at least three words taken from it whole.
func copies(text, source string, run int) bool {
	have := words(text)
	if len(have) < run {
		run = max(len(have), 3)
	}
	all := " " + strings.Join(words(source), " ") + " "
	for i := 0; i+run <= len(have); i++ {
		if strings.Contains(all, " "+strings.Join(have[i:i+run], " ")+" ") {
			return true
		}
	}
	return false
}
