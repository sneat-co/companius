package dbo4companius

import (
	"fmt"

	"github.com/dal-go/dalgo/record"
	"github.com/strongo/validation"
)

// CompanyBase holds information shared by CompanyDbo and company brief structs.
type CompanyBase struct {
	Kind  string `json:"kind" firestore:"kind"` // either "private" or "work"
	Type  string `json:"type" firestore:"type"` // e.g. personal, family, work
	Title string `json:"title,omitempty" firestore:"title,omitempty"`
}

// Validate returns an error if the company base is not valid.
func (v CompanyBase) Validate() error {
	if v.Kind == "" {
		return validation.NewErrRecordIsMissingRequiredField("kind")
	}
	if v.Type == "" {
		return validation.NewErrRecordIsMissingRequiredField("type")
	}
	if v.Kind == "private" {
		if v.Title != "" {
			return validation.NewErrBadRecordFieldValue("title", "should be empty for private company")
		}
	} else if v.Title == "" {
		return validation.NewErrRecordIsMissingRequiredField("title")
	}
	return nil
}

// CompanyDbo holds information about a family, work, or personal company.
type CompanyDbo struct {
	CompanyBase
	// NumberOf keeps counts of members, documents, and other company resources.
	NumberOf map[string]int `json:"numberOf" firestore:"numberOf"`
}

// Validate returns an error if the company is not valid.
func (v CompanyDbo) Validate() error {
	if err := v.CompanyBase.Validate(); err != nil {
		return err
	}
	for key, count := range v.NumberOf {
		if count < 0 {
			return validation.NewErrBadRecordFieldValue("numberOf."+key, fmt.Sprintf("value expected to be positive, got: %d", count))
		}
	}
	return nil
}

// Company is a typed record envelope for CompanyDbo.
type Company = record.DataWithID[string, *CompanyDbo]
