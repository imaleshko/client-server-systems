package task06

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareFiles(t *testing.T) {
	t.Run("спільні та унікальні рядки", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "file1.txt")
		file2 := filepath.Join(dir, "file2.txt")
		result := filepath.Join(dir, "result.txt")

		if err := os.WriteFile(file1, []byte("рядок1\nрядок2\nрядок3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file2, []byte("рядок3\nрядок4\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := compareFiles(file1, file2, result); err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		got, err := os.ReadFile(result)
		if err != nil {
			t.Fatal(err)
		}

		want := "рядок1\nрядок2\nрядок4\n"
		if string(got) != want {
			t.Errorf("отримано:\n%q\nочікувалось:\n%q", string(got), want)
		}
	})

	t.Run("однакові файли дають порожній результат", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "file1.txt")
		file2 := filepath.Join(dir, "file2.txt")
		result := filepath.Join(dir, "result.txt")

		content := []byte("рядок1\nрядок2\n")
		if err := os.WriteFile(file1, content, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file2, content, 0o600); err != nil {
			t.Fatal(err)
		}

		if err := compareFiles(file1, file2, result); err != nil {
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

	t.Run("відсутній вхідний файл повертає помилку", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "nonexistent.txt")
		file2 := filepath.Join(dir, "file2.txt")
		result := filepath.Join(dir, "result.txt")

		if err := os.WriteFile(file2, []byte("дані\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		err := compareFiles(file1, file2, result)
		if err == nil {
			t.Fatal("очікувалась помилка для неіснуючого файлу, отримано nil")
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("очікувалась помилка os.ErrNotExist, отримано: %v", err)
		}
	})
}
