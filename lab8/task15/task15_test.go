package task15

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestSumOfEvenInFile(t *testing.T) {
	t.Run("обчислює суму парних чисел", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "file.txt")
		result := filepath.Join(dir, "result.txt")

		content := "10 -4 7\n3 2 15\n-1 8\n"
		if err := os.WriteFile(input, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := sumOfEvenInFile(input, result); err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		got, err := os.ReadFile(result)
		if err != nil {
			t.Fatal(err)
		}

		want := "Сума парних чисел: 16\n"
		if string(got) != want {
			t.Errorf("отримано:\n%q\nочікувалось:\n%q", string(got), want)
		}
	})

	t.Run("нечислові дані повертають помилку парсингу", func(t *testing.T) {
		dir := t.TempDir()
		input := filepath.Join(dir, "invalid.txt")
		result := filepath.Join(dir, "result.txt")

		if err := os.WriteFile(input, []byte("4 abc 8\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		err := sumOfEvenInFile(input, result)
		if err == nil {
			t.Fatal("очікувалась помилка парсингу, отримано nil")
		}
		if !errors.Is(err, strconv.ErrSyntax) {
			t.Errorf("очікувалась помилка strconv.ErrSyntax, отримано: %v", err)
		}
	})
}
