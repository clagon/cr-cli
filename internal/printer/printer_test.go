package printer

import (
	"bytes"
	"testing"
)

func TestPrinter_JSON(t *testing.T) {
	var buf bytes.Buffer
	p := New(&buf)
	data := map[string]string{"foo": "bar"}
	err := p.JSON(data)
	if err != nil {
		t.Fatalf("JSON failed: %v", err)
	}

	expected := "{\n  \"foo\": \"bar\"\n}\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestPrinter_KeyValue(t *testing.T) {
	var buf bytes.Buffer
	p := New(&buf)
	pairs := [][2]string{
		{"NAME", "Clash Royale"},
		{"TAG", "#ABC123"},
	}
	err := p.KeyValue(pairs)
	if err != nil {
		t.Fatalf("KeyValue failed: %v", err)
	}

	expected := "NAME:  Clash Royale\nTAG:   #ABC123\n"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}
}

func TestPrinter_Table(t *testing.T) {
	t.Run("with data", func(t *testing.T) {
		var buf bytes.Buffer
		p := New(&buf)
		header := []string{"RANK", "NAME", "TAG"}
		rows := [][]string{
			{"1", "Alice", "#A1"},
			{"2", "Bob", "#B2"},
		}
		err := p.Table(header, rows)
		if err != nil {
			t.Fatalf("Table failed: %v", err)
		}

		expected := "RANK  NAME   TAG\n1     Alice  #A1\n2     Bob    #B2\n"
		if buf.String() != expected {
			t.Errorf("expected %q, got %q", expected, buf.String())
		}
	})

	t.Run("empty data", func(t *testing.T) {
		var buf bytes.Buffer
		p := New(&buf)
		header := []string{"RANK", "NAME"}
		err := p.Table(header, nil)
		if err != nil {
			t.Fatalf("Table failed: %v", err)
		}

		expected := "該当するデータがありません\n"
		if buf.String() != expected {
			t.Errorf("expected %q, got %q", expected, buf.String())
		}
	})
}
