package todos

import "errors"

var (
	ErrInvalidTitle       = errors.New("title must be between 1 and 200 characters")
	ErrInvalidDescription = errors.New("description is too long")
)

// Title represents Todo title
type Title struct {
	value string
}

func NewTitle(value string) (Title, error) {
	if len(value) < 1 || len(value) > 200 {
		return Title{}, ErrInvalidTitle
	}
	return Title{value: value}, nil
}

func (t Title) String() string {
	return t.value
}

// Description represents Todo description
type Description struct {
	value string
}

func NewDescription(value string) (Description, error) {
	// Description is optional, so empty string is valid
	// No maximum length constraint in domain (database handles it)
	return Description{value: value}, nil
}

func (d Description) String() string {
	return d.value
}

func (d Description) IsEmpty() bool {
	return d.value == ""
}
