package audit

import (
	"regexp"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type Signals struct {
	PageCount        int
	DuplicateOf      int
	IsShort          bool
	IsIncomplete     bool
	IsNonEnglish     bool
	IsBookChapter    bool
	HasReviewTitle   bool
	HasReviewMethod  bool
	HasProtocol      bool
	HasEmpiricalPart bool
	IsEducation      bool
	HasSETerm        bool
}

func (signals Signals) isPlainReview() bool {
	return signals.HasReviewTitle && signals.HasReviewMethod && !signals.HasProtocol &&
		!signals.HasEmpiricalPart && !signals.IsBookChapter
}

func (signals Signals) Names() []string {
	var names []string
	for _, flag := range []struct {
		name  string
		isSet bool
	}{
		{"duplicate", signals.DuplicateOf > 0},
		{"short-pages", signals.IsShort},
		{"incomplete", signals.IsIncomplete},
		{"non-english", signals.IsNonEnglish},
		{"book-chapter", signals.IsBookChapter},
		{"review-title", signals.HasReviewTitle},
		{"review-method", signals.HasReviewMethod},
		{"protocol", signals.HasProtocol},
		{"empirical-part", signals.HasEmpiricalPart},
		{"education", signals.IsEducation},
		{"se-term", signals.HasSETerm},
	} {
		if flag.isSet {
			names = append(names, flag.name)
		}
	}
	return names
}

type Detector struct {
	incompleteTitle *regexp.Regexp
	incompleteVenue *regexp.Regexp
	reviewTitle     *regexp.Regexp
	reviewMethod    *regexp.Regexp
	protocol        *regexp.Regexp
	empirical       *regexp.Regexp
	education       *regexp.Regexp
	seTerm          *regexp.Regexp
	language        languageGuesser
}

func NewDetector() Detector {
	return Detector{
		incompleteTitle: regexp.MustCompile(`(?i)doctoral\s+(symposium|consortium)|ph\.?d\.?\s+(symposium|forum)|` +
			`\bkeynote\b|invited\s+talk|^\s*(editorial|preface|foreword|front\s+matter|back\s+matter|tutorial)\b|` +
			`^\s*\d+(st|nd|rd|th)\s+(international\s+)?workshop\b`),
		incompleteVenue: regexp.MustCompile(`(?i)\bposters?\b|extended\s+abstracts?`),
		reviewTitle: regexp.MustCompile(`(?i)\b(review|survey|mapping|state[- ]of[- ]the[- ]art|overview|` +
			`literature|meta-?analysis|tertiary|SLR|SoK)\b`),
		reviewMethod: regexp.MustCompile(`(?i)systematic(ally)?\s+(literature\s+)?(review|mapping|map|search)|` +
			`mapping\s+stud(y|ies)|tertiary\s+stud(y|ies)|multi-?vocal|(grey|gray)\s+literature|` +
			`scoping\s+review|rapid\s+review|meta-?analys[ie]s|snowballing|kitchenham|` +
			`\b\d{2,}\s+(primary\s+|selected\s+|relevant\s+|peer-reviewed\s+)?(studies|papers|articles|publications)\b`),
		protocol: regexp.MustCompile(`(?i)(review|mapping)\s+protocol|protocol\s+(for|of)\s+(a|the)\s+` +
			`(systematic|mapping|scoping)|mapping\s+study\s+design`),
		empirical: regexp.MustCompile(`(?i)\binterview(s|ed|ing)?\b|questionnaire|` +
			`\bsurvey(ed)?\s+(of|with|among)?\s*\d+|` +
			`\b\d+\s+(practitioners|respondents|participants|developers|professionals|experts)\b|` +
			`case\s+stud(y|ies)\s+(at|in|with)\s|controlled\s+experiment|` +
			`\bwe\s+(propose|present|introduce|develop|design|implement)\s+(a|an|the|our)\s+(new\s+|novel\s+)?` +
			`(approach|tool|framework|method|technique|model|prototype)\b`),
		education: regexp.MustCompile(`(?i)\b(teach(ing)?|students?|courses?|curricul(um|a)|classroom|` +
			`education(al)?|learners?)\b`),
		seTerm: regexp.MustCompile(`(?i)software|requirement|\btest(s|ing)?\b|source\s+code|\bcode\b|developer|` +
			`programm|agile|scrum|devops|architect|maintenan|refactor|debug|\bbugs?\b|defect|\bUML\b|` +
			`model-driven|microservice|low-code|open\s+source|continuous\s+(integration|delivery|deployment)|` +
			`technical\s+debt|formal\s+(method|verification|specification)|verification|smart\s+contract|\bAPIs?\b`),
		language: newLanguageGuesser(),
	}
}

func (detector Detector) Inspect(article screening.Article) Signals {
	text := article.Title + "\n" + article.Abstract
	pages := article.PageCount()
	documentType := textkey.Fold(article.DocumentType)
	return Signals{
		PageCount: pages,
		IsShort:   pages > 0 && pages <= maxShortPages,
		IsIncomplete: detector.incompleteTitle.MatchString(article.Title) ||
			detector.incompleteVenue.MatchString(article.Venue),
		IsNonEnglish:     detector.language.isNonEnglish(text),
		IsBookChapter:    documentType == "chapter" || documentType == "living reference work entry",
		HasReviewTitle:   detector.reviewTitle.MatchString(article.Title),
		HasReviewMethod:  detector.reviewMethod.MatchString(text),
		HasProtocol:      detector.protocol.MatchString(text),
		HasEmpiricalPart: detector.empirical.MatchString(article.Abstract),
		IsEducation:      detector.education.MatchString(text),
		HasSETerm: detector.seTerm.MatchString(
			text + "\n" + article.AuthorKeywords + "\n" + article.Keywords + "\n" + article.Venue,
		),
	}
}
