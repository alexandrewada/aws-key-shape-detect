package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,_:=Process("AKIAIOSFODNN7EXAMPLE"); if out!="count=1"{t.Fatal(out)} }
