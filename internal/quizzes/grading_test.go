package quizzes

import (
	"context"
	"errors"
	"testing"
)

func TestAnswersMatch_acceptsTheSameAnswerWrittenAnotherWay(t *testing.T) {
	cases := []struct{ name, expected, actual string }{
		{"case and spacing", "Cellular   respiration", "  cellular respiration "},
		{"missing accents", "fotossíntese", "fotossintese"},
		{"missing cedilla and tilde", "Revolução Francesa", "revolucao francesa"},
		{"extra accent", "núcleo", "nucléo"},
		{"final period", "Mitocôndria.", "mitocondria"},
		{"quotes and commas", "\"liberdade, igualdade\"", "liberdade igualdade"},
		{"article added", "mitocôndria", "a mitocôndria"},
		{"article left out", "O ciclo de Krebs", "ciclo de Krebs"},
		{"preposition left out", "ciclo de Krebs", "ciclo Krebs"},
		{"another article", "um catalisador", "o catalisador"},
		{"english article", "The mitochondrion", "mitochondrion"},
		{"hyphen as space", "guarda-roupa", "guarda roupa"},
		{"words joined", "guarda-roupa", "guardaroupa"},
		{"missing letter", "mitocôndria", "mitocondia"},
		{"extra letter", "mitocôndria", "mitocondrria"},
		{"swapped letters", "fotossíntese", "fotossintsee"},
		{"s for z", "organização", "organisação"},
		{"one typo in each word", "respiração celular", "respiraçao celulr"},
		{"plural", "célula", "células"},
		{"decimal comma", "3,14", "3.14"},
		{"symbols kept", "Na+", "na+"},
		{"exclamation after a word", "Independência ou morte!", "independencia ou morte"},
		{"aside in parentheses", "mitocôndria (organela)", "mitocôndria organela"},
		{"same expression", "(2 + 3) * 4", "(2 + 3) * 4."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !answersMatch(tc.expected, tc.actual) {
				t.Errorf("answersMatch(%q, %q) = false", tc.expected, tc.actual)
			}
		})
	}
}

func TestAnswersMatch_keepsWrongAnswersWrong(t *testing.T) {
	cases := []struct{ name, expected, actual string }{
		{"empty", "base", "   "},
		{"only punctuation", "base", "?!"},
		{"different term", "ácido", "base"},
		{"digits swapped", "1789", "1798"},
		{"number missing a digit", "1000000", "100000"},
		{"decimal point moved", "1,5", "15"},
		{"sign dropped", "-5", "5"},
		{"charge dropped", "Na+", "Na"},
		{"another language symbol", "C++", "C#"},
		{"number inside the answer", "Revolução de 1930", "Revolução de 1932"},
		{"negation added", "é solúvel", "não é solúvel"},
		{"negation dropped", "não conduz corrente", "conduz corrente"},
		{"negating prefix", "simétrico", "assimétrico"},
		{"short near word", "mitose", "meiose"},
		{"short word with a letter gone", "mitose", "miose"},
		{"alcohol for alkane", "metano", "metanol"},
		{"alkane for alcohol", "propanol", "propano"},
		{"vowel changes the compound", "sulfato", "sulfeto"},
		{"prefix changes the meaning", "hipertensão", "hipotensão"},
		{"inter for intra", "intercelular", "intracelular"},
		{"c and s name different things", "citosina", "citocina"},
		{"blood type letter", "O negativo", "A negativo"},
		{"final letter is not an article", "vitamina A", "vitamina"},
		{"article glued to the word", "a moral", "amoral"},
		{"half the answer", "respiração celular", "respiração"},
		{"extra word", "respiração", "respiração anaeróbica"},
		{"roman numeral", "século XVIII", "século XVII"},
		{"blood group left out", "O negativo", "negativo"},
		{"letter of a list left out", "vitaminas A e C", "vitaminas e C"},
		{"factorial dropped", "5!", "5"},
		{"factorial of a letter", "n!", "n"},
		{"grouping dropped", "(2 + 3) * 4", "2 + 3 * 4"},
		{"prime dropped", "f'(x)", "f(x)"},
		{"another bracket", "[0, 1]", "(0, 1)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if answersMatch(tc.expected, tc.actual) {
				t.Errorf("answersMatch(%q, %q) = true", tc.expected, tc.actual)
			}
		})
	}
}

type fakeJudge struct {
	verdict bool
	err     error
	calls   []string
}

func (f *fakeJudge) Equivalent(_ context.Context, question, expected, answer string) (bool, error) {
	f.calls = append(f.calls, question+" | "+expected+" | "+answer)
	return f.verdict, f.err
}

func TestSubmitAnswer_asksTheJudgeOnlyWhenTheTextDoesNotSettleIt(t *testing.T) {
	cases := []struct {
		name             string
		expected, answer string
		judge            fakeJudge
		correct          bool
		asked            bool
	}{
		{name: "small typo", expected: "fotossíntese", answer: "fotosintese", judge: fakeJudge{}, correct: true},
		{name: "same text", expected: "fotossíntese", answer: "Fotossintese", judge: fakeJudge{}, correct: true},
		{name: "paraphrase accepted", expected: "produz energia", answer: "gera ATP para a célula", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "judge says no", expected: "ácido", answer: "base", judge: fakeJudge{}, asked: true},
		{name: "judge unreachable", expected: "produz energia", answer: "gera ATP", judge: fakeJudge{verdict: true, err: errors.New("connection refused")}, asked: true},
		{name: "empty answer", expected: "base", answer: "  ", judge: fakeJudge{verdict: true}},
		{name: "different number", expected: "1789", answer: "1798", judge: fakeJudge{verdict: true}},
		{name: "negated answer", expected: "é solúvel", answer: "não é solúvel", judge: fakeJudge{verdict: true}},
		{name: "number written in words", expected: "2", answer: "dois", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "same value with a decimal", expected: "5", answer: "5.0", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "same value as a power of ten", expected: "1000", answer: "1e3", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "same value with leading zeros", expected: "7 dias", answer: "007 dias da semana", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "long numbers one apart", expected: "10000000000000000001", answer: "10000000000000000002", judge: fakeJudge{verdict: true}},
		{name: "thousands separator PT-BR", expected: "1.000", answer: "1000", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "fraction equals decimal", expected: "1/2", answer: "0,5", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "percent equals decimal", expected: "50%", answer: "0,5", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "spaced minus sign", expected: "-5", answer: "- 5", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "percent with space", expected: "50%", answer: "50 %", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "percent in Portuguese words", expected: "50%", answer: "50 por cento", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "year range with spaces", expected: "1939-1945", answer: "1939 - 1945", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "date slash vs dash", expected: "15/11/1889", answer: "15-11-1889", judge: fakeJudge{verdict: true}, correct: true, asked: true},
		{name: "decimal of 3 digits still blocked", expected: "3.141", answer: "3141", judge: fakeJudge{verdict: true}},
		{name: "mixed thousands and decimal", expected: "1.000,500", answer: "1000,5", judge: fakeJudge{verdict: true}, correct: true, asked: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newQuizFixture(t)
			s := f.service
			judge := tc.judge
			s.SetJudge(&judge)
			quiz, err := s.CreateQuiz(f.noteID, "Grading")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.AddItem(quiz.ID, ItemInput{Type: ItemTyped, Prompt: "What is asked?", Answer: tc.expected}); err != nil {
				t.Fatal(err)
			}
			view, err := s.StartAttempt(quiz.ID)
			if err != nil {
				t.Fatal(err)
			}
			question, err := s.SubmitAnswer(view.Attempt.ID, view.Questions[0].ID, tc.answer)
			if err != nil {
				t.Fatal(err)
			}
			if question.Correct != tc.correct {
				t.Errorf("correct = %v, want %v", question.Correct, tc.correct)
			}
			if asked := len(judge.calls) > 0; asked != tc.asked {
				t.Errorf("judge calls = %v, want asked %v", judge.calls, tc.asked)
			}
			stored, err := s.GetAttempt(view.Attempt.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Questions[0].Correct != tc.correct {
				t.Errorf("stored correct = %v, want %v", stored.Questions[0].Correct, tc.correct)
			}
		})
	}
}
