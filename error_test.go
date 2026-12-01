// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2024 Steadybit GmbH

package extension_kit

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestWrapError(t *testing.T) {
	tests := []struct {
		name string
		arg  error
		want *ExtensionError
	}{
		{
			name: "nil error",
		},
		{
			name: "error",
			arg:  errors.New("some error"),
			want: &ExtensionError{Title: "some error"},
		},
		{
			name: "ExtensionError",
			arg:  &ExtensionError{Title: "ext error"},
			want: &ExtensionError{Title: "ext error"},
		},
		{
			name: "ExtensionError value",
			arg:  ExtensionError{Title: "ext error", Detail: new("why")},
			want: &ExtensionError{Title: "ext error", Detail: new("why")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WrapError(tt.arg); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WrapError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAsExtensionError(t *testing.T) {
	scaled := ExtensionError{Title: "Failed to scale deployment shop/checkout", Detail: new("403 Forbidden")}
	tests := []struct {
		name string
		arg  error
		want *ExtensionError
	}{
		{
			name: "nil error",
		},
		{
			name: "plain error gets the default title and keeps its text as detail",
			arg:  errors.New("connection refused"),
			want: &ExtensionError{Title: "Failed to start action.", Detail: new("connection refused")},
		},
		{
			name: "value, as returned by ToError",
			arg:  scaled,
			want: &scaled,
		},
		{
			name: "pointer",
			arg:  &scaled,
			want: &scaled,
		},
		{
			name: "value wrapped with %w",
			arg:  fmt.Errorf("start: %w", scaled),
			want: &scaled,
		},
		{
			name: "pointer wrapped with %w",
			arg:  fmt.Errorf("start: %w", &scaled),
			want: &scaled,
		},
		{
			name: "typed nil pointer gets the default title instead of panicking",
			arg:  (*ExtensionError)(nil),
			want: &ExtensionError{Title: "Failed to start action."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AsExtensionError(tt.arg, "Failed to start action."); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AsExtensionError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToError(t *testing.T) {
	tests := []struct {
		name  string
		title string
		err   error
		want  ExtensionError
	}{
		{
			name:  "nil error",
			title: "some title",
			want:  ExtensionError{Title: "some title"},
		},
		{
			name:  "some error",
			title: "some title",
			err:   errors.New("some error"),
			want:  ExtensionError{Title: "some title", Detail: new("some error")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToError(tt.title, tt.err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToError() = %v, want %v", got, tt.want)
			}
		})
	}
}
