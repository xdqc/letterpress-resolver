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
	time.Sleep(1 * time.Second)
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
		if ds.Pairs != nil {
			for _, p := range ds.Pairs {
				if p.LearningToken != nil {
					fmt.Printf("%-15s%s\n", *p.LearningToken, *p.FromToken)
				}
				if p.LearningWord != nil {
					fmt.Printf("%-15s%s\n", *p.LearningWord, *p.Translation)
				}
			}
		}
		if ds.ChallengeResponseTrackingProperties.BestSolution != nil {
			fmt.Printf("%v\n", *ds.ChallengeResponseTrackingProperties.BestSolution)
		}
	}
	println(duolingoSession.Metadata.Explanation)
}

// Trim duolingo challenge wrong choices
func trimDuolingoChoices(s string) string {
	var reps []string

	// Type.1 Choices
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
			if i == 0 { // only label the first word
				// Look for the "text" field
				if start := strings.Index(t, `"text":"`); start != -1 {
					start += len(`"text":"`)                     // Move to the start of the actual text value
					end := strings.Index(t[start:], `"`) + start // Find the closing quote
					// Insert "0" before the closing quote
					ts[i] = t[:end] + " " + strconv.Itoa(i) + t[end:]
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

	// Type.2 Complete blanks (listen_complete stuck)
	reDisplayTokens := regexp.MustCompile(`"displayTokens":\[([^\]]+)\]`)
	matchDisplayTokens := reDisplayTokens.FindAllString(s, -1)
	for _, mdt := range matchDisplayTokens {
		nmdt := strings.ReplaceAll(mdt, `"isBlank":true}`, `"isBlank":false},{"text":"","isBlank":true}`)
		reps = append(reps, mdt)
		reps = append(reps, nmdt)
	}

	// Type.3 Textarea input
	reVertices := regexp.MustCompile(`"vertices":\[(.*?)\],"language":`)
	matchVertices := reVertices.FindAllString(s, -1)
	for _, ov := range matchVertices {
		nv := `"vertices":[[{"to":1,"lenient":""}],[]],"language":`
		reps = append(reps, ov)
		reps = append(reps, nv)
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
