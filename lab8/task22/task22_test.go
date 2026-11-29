package task22

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadJson(t *testing.T) {
	t.Run("коректний JSON з усіма заповненими полями", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "full.json")
		content := `{
			"project": {
				"name": "Residential Complex",
				"location": {
					"address": "456 Oak Street",
					"city": "London",
					"zipcode": "90001"
				},
				"contractors": [
					{"name": "ABC Construction", "phone": "+3 123-456-7890", "email": "abc@example.com"},
					{"name": "CDS", "phone": "+3 987-654-3210", "email": "cds@example.com"}
				],
				"architect": {
					"name": "David Heksler",
					"phone": "+3 555-555-5555",
					"email": "dprex@example.com"
				},
				"budget": 1000000,
				"start_date": "2022-01-01",
				"end_date": "2023-01-01",
				"progress": 70,
				"documents": ["plan.pdf", "permit.pdf"]
			}
		}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readJson(path)
		if err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}

		want := projectFile{
			Project: project{
				Name: "Residential Complex",
				Location: location{
					Address: "456 Oak Street",
					City:    "London",
					Zipcode: "90001",
				},
				Contractors: []contact{
					{Name: "ABC Construction", Phone: "+3 123-456-7890", Email: "abc@example.com"},
					{Name: "CDS", Phone: "+3 987-654-3210", Email: "cds@example.com"},
				},
				Architect: contact{
					Name:  "David Heksler",
					Phone: "+3 555-555-5555",
					Email: "dprex@example.com",
				},
				Budget:    1000000,
				StartDate: "2022-01-01",
				EndDate:   "2023-01-01",
				Progress:  70,
				Documents: []string{"plan.pdf", "permit.pdf"},
			},
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("отримано:\n%+v\nочікувалось:\n%+v", got, want)
		}
	})

	t.Run("JSON з null-значенням у documents", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "null.json")
		content := `{"project": {"name": "Test Project", "documents": null}}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readJson(path)
		if err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}
		if got.Project.Documents != nil {
			t.Errorf("очікувався nil для documents, отримано: %v", got.Project.Documents)
		}
	})

	t.Run("JSON з відсутніми полями", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "partial.json")
		content := `{"project": {"name": "Minimal", "budget": 5000}}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readJson(path)
		if err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}
		if got.Project.Name != "Minimal" || got.Project.Budget != 5000 {
			t.Errorf("некоректні заповнені поля: %+v", got.Project)
		}
		if (got.Project.Location != location{}) || got.Project.Progress != 0 || got.Project.Documents != nil {
			t.Errorf("очікувались нульові значення для пропущених полів: %+v", got.Project)
		}
	})

	t.Run("порожній масив та порожній обʼєкт", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "empty.json")
		content := `{"project": {"location": {}, "contractors": [], "documents": []}}`
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := readJson(path)
		if err != nil {
			t.Fatalf("очікувалась відсутність помилки, отримано: %v", err)
		}
		if (got.Project.Location != location{}) {
			t.Errorf("очікувалась порожня location, отримано: %+v", got.Project.Location)
		}
		if len(got.Project.Contractors) != 0 || len(got.Project.Documents) != 0 {
			t.Errorf("очікувались порожні зрізи, отримано contractors=%v, documents=%v",
				got.Project.Contractors, got.Project.Documents)
		}
	})

	t.Run("некоректний JSON повертає помилку синтаксису", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "invalid.json")
		if err := os.WriteFile(path, []byte(`{"project": {broken}`), 0o600); err != nil {
			t.Fatal(err)
		}

		_, err := readJson(path)
		if err == nil {
			t.Fatal("очікувалась помилка синтаксису JSON, отримано nil")
		}
	})
}

func TestSaveJson(t *testing.T) {
	t.Run("зберігає структуру у файл без втрати даних", func(t *testing.T) {
		dir := t.TempDir()
		output := filepath.Join(dir, "result.json")

		data := projectFile{
			Project: project{
				Name:      "Tower",
				Location:  location{Address: "1 Main St", City: "Kyiv", Zipcode: "01001"},
				Architect: contact{Name: "Ivan", Phone: "+380000000000", Email: "ivan@example.com"},
				Budget:    250000,
				Progress:  50,
				Documents: nil,
			},
		}

		if err := saveJson(data, output); err != nil {
			t.Fatalf("помилка збереження: %v", err)
		}

		loaded, err := readJson(output)
		if err != nil {
			t.Fatalf("помилка повторного читання: %v", err)
		}

		if !reflect.DeepEqual(loaded, data) {
			t.Errorf("дані після збереження відрізняються:\nотримано:   %+v\nочікувалось: %+v", loaded, data)
		}
	})
}

func TestUpdateField(t *testing.T) {
	t.Run("оновлює поля проєкту", func(t *testing.T) {
		p := &project{}

		if err := updateField(p, "name", "New Complex"); err != nil {
			t.Fatal(err)
		}
		if err := updateField(p, "location.city", "Uzhhorod"); err != nil {
			t.Fatal(err)
		}
		if err := updateField(p, "budget", "500000"); err != nil {
			t.Fatal(err)
		}
		if err := updateField(p, "progress", "85"); err != nil {
			t.Fatal(err)
		}
		if err := updateField(p, "documents", "plan.pdf, permit.pdf"); err != nil {
			t.Fatal(err)
		}

		if p.Name != "New Complex" || p.Location.City != "Uzhhorod" || p.Budget != 500000 || p.Progress != 85 {
			t.Errorf("некоректно оновлені поля: %+v", p)
		}
		if !reflect.DeepEqual(p.Documents, []string{"plan.pdf", "permit.pdf"}) {
			t.Errorf("documents: отримано %v", p.Documents)
		}

		if err := updateField(p, "documents", "null"); err != nil {
			t.Fatal(err)
		}
		if p.Documents != nil {
			t.Errorf("очікувався nil після скидання documents, отримано: %v", p.Documents)
		}
	})
}
