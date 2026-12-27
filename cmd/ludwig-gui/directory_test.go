package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStartDirectory(t *testing.T) {
	assert.Equal(t, "/work", startDirectory("/work", "/home/me"))
	for _, pwd := range []string{"", "/", "//", "work"} {
		assert.Equal(t, "/home/me", startDirectory(pwd, "/home/me"), "%q", pwd)
	}
}
