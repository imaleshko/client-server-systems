package task07

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReverseWordsInFile(t *testing.T) {
	t.Run("перевертає обернені слова", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "file.txt")
		result := filepath.Join(dir, "result.txt")

		content := "привіт світ\n123\n"
		if err := os.WriteFile(input, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := reverseWordsInFile(input, result); err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		got, err := os.ReadFile(result)
		if err != nil {
			t.Fatal(err)
		}

		want := "тівирп тівс\n321\n"
		if string(got) != want {
			t.Errorf("отримано:\n%q\nочікувалось:\n%q", string(got), want)
		}
	})

	t.Run("порожній файл дає порожній результат", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "empty.txt")
		result := filepath.Join(dir, "result.txt")

		if err := os.WriteFile(input, []byte(""), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := reverseWordsInFile(input, result); err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		got, err := os.ReadFile(result)
		if err != nil {
			t.Fatal(err)
		}

		if string(got) != "" {
			t.Errorf("очікувався порожній файл, отримано: %q", string(got))
		}
	})
}
