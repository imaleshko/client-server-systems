package task11

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestExtremesInFile(t *testing.T) {
	t.Run("знаходить максимум і мінімум", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "file.txt")
		result := filepath.Join(dir, "result.txt")

		content := "10 -5 42\n0 17 -15\n8\n"
		if err := os.WriteFile(input, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := extremesInFile(input, result); err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		got, err := os.ReadFile(result)
		if err != nil {
			t.Fatal(err)
		}

		want := "Найбільше число: 42\nНайменше число: -15\n"
		if string(got) != want {
			t.Errorf("отримано:\n%q\nочікувалось:\n%q", string(got), want)
		}
	})

	t.Run("нечислові дані повертають помилку парсингу", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "invalid.txt")
		result := filepath.Join(dir, "result.txt")

		if err := os.WriteFile(input, []byte("10 abc 20\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		err := extremesInFile(input, result)
		if err == nil {
			t.Fatal("очікувалась помилка парсингу, отримано nil")
		}
		if !errors.Is(err, strconv.ErrSyntax) {
			t.Errorf("очікувалась помилка strconv.ErrSyntax, отримано: %v", err)
		}
	})
}
