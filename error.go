// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2024 Steadybit GmbH

// Package extension_kit provides utilities to handle extension errors.
package extension_kit

import (
	"errors"
	"fmt"
)

// ExtensionError is a generalization over ActionKit and DiscoveryKit error types. They are structurally identical
// and can be used interchangeably.
type ExtensionError struct {
	// A human-readable explanation specific to this occurrence of the problem.
	Detail *string `json:"detail,omitempty"`

	// A URI reference that identifies the specific occurrence of the problem.
	Instance *string `json:"instance,omitempty"`

	// A short, human-readable summary of the problem type.
	Title string `json:"title"`

	// A URI reference that identifies the problem type.
	Type *string `json:"type,omitempty"`
}

func (e ExtensionError) Error() string {
	if e.Detail != nil {
		return fmt.Sprintf("%s: %s", e.Title, *e.Detail)
	}
	return e.Title
}

// ToError converts an error to an ExtensionError.
func ToError(title string, err error) ExtensionError {
	if err != nil {
		return ExtensionError{Title: title, Detail: new(err.Error())}
	} else {
		return ExtensionError{Title: title}
	}
}

// WrapError if the error is an ExtensionError, it is returned as is. Otherwise, a new ExtensionError is with the error as title.
// Like AsExtensionError it finds an ExtensionError returned as a value, as a pointer or wrapped with %w.
func WrapError(err error) *ExtensionError {
	if err == nil {
		return nil
	}
	if extErr, found := findExtensionError(err); found {
		if extErr == nil {
			return &ExtensionError{Title: "unknown error"}
		}
		return extErr
	}
	return &ExtensionError{Title: err.Error()}
}

// AsExtensionError returns the ExtensionError in err's chain, or wraps err in a new one titled defaultTitle with err's
// text as the detail. It returns nil for a nil error.
//
// It finds an ExtensionError however it was returned: as a value (what ToError returns), as a pointer, or wrapped with
// %w. Use it wherever an error is turned into a response, so the title an extension chose reaches the user instead of a
// generic one like "Failed to start action.". When the ExtensionError is wrapped, the wrapping text is not added: the
// title and detail the extension set are what users see. A typed nil *ExtensionError gets just defaultTitle.
func AsExtensionError(err error, defaultTitle string) *ExtensionError {
	if err == nil {
		return nil
	}
	if extErr, found := findExtensionError(err); found {
		if extErr == nil {
			return &ExtensionError{Title: defaultTitle}
		}
		return extErr
	}
	return new(ToError(defaultTitle, err))
}

// findExtensionError reports whether err's chain holds an ExtensionError, as a value or a pointer. found is true with a
// nil result for a typed nil *ExtensionError, whose Error() would panic.
func findExtensionError(err error) (extErr *ExtensionError, found bool) {
	var ptr *ExtensionError
	if errors.As(err, &ptr) {
		return ptr, true
	}
	var val ExtensionError
	if errors.As(err, &val) {
		return &val, true
	}
	return nil, false
}
