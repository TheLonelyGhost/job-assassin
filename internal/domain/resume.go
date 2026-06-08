package domain

// JSONResume represents a JSON Resume v1.0.0 document.
type JSONResume struct {
	Basics       interface{}   `json:"basics,omitempty"`
	Work         []interface{} `json:"work,omitempty"`
	Volunteer    []interface{} `json:"volunteer,omitempty"`
	Education    []interface{} `json:"education,omitempty"`
	Awards       []interface{} `json:"awards,omitempty"`
	Certificates []interface{} `json:"certificates,omitempty"`
	Publications []interface{} `json:"publications,omitempty"`
	Skills       []interface{} `json:"skills,omitempty"`
	Languages    []interface{} `json:"languages,omitempty"`
	Interests    []interface{} `json:"interests,omitempty"`
	References   []interface{} `json:"references,omitempty"`
	Projects     []interface{} `json:"projects,omitempty"`
	Meta         interface{}   `json:"meta,omitempty"`
}

// MasterResume is the candidate's full, untailored resume in JSON Resume format.
type MasterResume struct {
	JSONResume
}
