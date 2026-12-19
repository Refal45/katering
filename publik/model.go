package publik

type Feature struct {
	Icon        string
	Title       string
	Description string
}

type Statistic struct {
	Value string
	Label string
}

type Step struct {
	Number      int
	Title       string
	Description string
}

type FAQ struct {
	Question string
	Answer   string
}

type Testimonial struct {
	Name     string
	Business string
	Message  string
	Avatar   string
}

type PublicPageData struct {
	Title        string
	Description  string
	ActivePage   string
	Statistics   []Statistic
	Features     []Feature
	Steps        []Step
	FAQs         []FAQ
	Testimonials []Testimonial
}
