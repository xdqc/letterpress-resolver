package solver

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Print challenges details
func printChallengesDetails(duolingoSession DuolingoSession) {
	time.Sleep(3 * time.Second)
	for index, ds := range duolingoSession.Challenges {
		fmt.Printf("\n%v\t\t%v\n", index, ds.ChallengeGeneratorIdentifier.SpecificType)
		println(ds.Prompt)
		if ds.Metadata.CorrectIndices != nil {
			fmt.Printf("%v\n", ds.Metadata.Sentences[ds.Metadata.CorrectIndices[0]].Sentence)
		}
		fmt.Printf("%v\n", ds.CorrectTokens)
		if ds.SolutionTranslation != nil {
			fmt.Printf("%v\n", *ds.SolutionTranslation)
		}
	}
	println(duolingoSession.Metadata.Explanation)
}

// Trim duolingo challenge wrong choices
func trimDuolingoChoices(s string) string {
	var reps []string
	// Eliminate wrong choices
	reWrongTokensChoices := regexp.MustCompile(`"wrongTokens":\[([^\]]+)\],"choices":\[([^\]]+)\]`)
	reWrongTokens := regexp.MustCompile(`"wrongTokens":\[([^\]]+)\]`)
	reChoices := regexp.MustCompile(`"choices":\[([^\]]+)\]`)
	reTokens := regexp.MustCompile(`\{"text":"[^\"]+"(?:,"tts":"[^\"]+")?\}`)

	matchWrongTokensChoices := reWrongTokensChoices.FindAllString(s, -1)
	for _, mwcs := range matchWrongTokensChoices {
		ms := reChoices.FindAllString(mwcs, -1)[0]
		ws := reWrongTokens.FindAllString(mwcs, -1)[0]
		ts := reTokens.FindAllString(ms, -1) // tokens
		wts := strings.Split(ws, ",")        // wrong tokens

		reps = append(reps, ms) // all choices
		trimNum := len(wts)

		for i, t := range ts {
			if !strings.Contains(t, "https:") {
				if i == 0 { // only label the first word
					ts[i] = strings.Replace(t, "\"}", " "+strconv.Itoa(i)+"\"}", 1) // non-voice-words being labeled with indexes
				}
			}
		}
		rs := "\"choices\":[" + strings.Join(ts[:len(ts)-trimNum], ",") + "]"
		reps = append(reps, rs) // all choices - wrong chioces
	}

	// Only tap the first!
	reIndices := regexp.MustCompile(`"correctIndices":\[([^\]]+)\]`)
	matchIndices := reIndices.FindAllString(s, -1)
	for _, cis := range matchIndices {
		if strings.Contains(cis, ",") {
			reps = append(reps, cis)
			reps = append(reps, "\"correctIndices\":[0]")
		}
	}
	replacer := strings.NewReplacer(reps...)
	news := replacer.Replace(s)
	// print("[" + s)
	return news
}

// Mark correct single choice
func markDuolingoSingleChoice(s string, duo []Challenge) string {
	for _, challenge := range duo {
		if challenge.Metadata.Sentences != nil {
			var sentences []string
			var mentences []string
			for _, sen := range challenge.Metadata.Sentences {
				sentences = append(sentences, "\""+sen.Sentence+"\"")
				if sen.Correct {
					mentences = append(mentences, "\""+sen.Sentence+" *\"")
				} else {
					mentences = append(mentences, "\""+sen.Sentence+"\"")
				}
			}
			s = strings.Replace(s, strings.Join(sentences, ","), strings.Join(mentences, ","), 1)
		}
		if challenge.Metadata.FormTokens != nil {
			for _, formToken := range challenge.Metadata.FormTokens {
				if formToken.FormOptions != nil {
					var tokens []string
					var mokens []string
					for _, token := range formToken.FormOptions {
						tokens = append(tokens, "\""+token.DisplayValue+"\"")
						if token.Correct {
							mokens = append(mokens, "\""+token.DisplayValue+" *\"")
						} else {
							mokens = append(mokens, "\""+token.DisplayValue+"\"")
						}
					}
					s = strings.Replace(s, strings.Join(tokens, ","), strings.Join(mokens, ","), 1)
				}
			}
		}
	}
	// println(",")
	// println(s + "]")
	return s
}
