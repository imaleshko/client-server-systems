package task22

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type projectFile struct {
	Project project `json:"project"`
}

type project struct {
	Name        string    `json:"name"`
	Location    location  `json:"location"`
	Contractors []contact `json:"contractors"`
	Architect   contact   `json:"architect"`
	Budget      int       `json:"budget"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	Progress    int       `json:"progress"`
	Documents   []string  `json:"documents"`
}

type location struct {
	Address string `json:"address"`
	City    string `json:"city"`
	Zipcode string `json:"zipcode"`
}

type contact struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

func readJson(fileName string) (projectFile, error) {
	var data projectFile
	dataByte, err := os.ReadFile(fileName)
	if err != nil {
		err = fmt.Errorf("помилка при читанні файлу %s: %w", fileName, err)
		return data, err
	}

	err = json.Unmarshal(dataByte, &data)
	if err != nil {
		err = fmt.Errorf("помилка при демаршалізації JSON: %w", err)
		return data, err
	}

	return data, nil
}

func saveJson(data projectFile, result string) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		err = fmt.Errorf("помилка при маршалізації JSON: %w", err)
		return err
	}

	err = os.WriteFile(result, append(bytes, '\n'), 0o600)
	if err != nil {
		err = fmt.Errorf("помилка при записі файлу %s: %w", result, err)
		return err
	}

	return nil
}

func updateField(p *project, field, value string) error {
	switch field {
	case "name":
		p.Name = value
	case "location.address":
		p.Location.Address = value
	case "location.city":
		p.Location.City = value
	case "location.zipcode":
		p.Location.Zipcode = value
	case "architect.name":
		p.Architect.Name = value
	case "architect.phone":
		p.Architect.Phone = value
	case "architect.email":
		p.Architect.Email = value
	case "budget":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("некоректне значення для budget: %w", err)
		}
		if v < 0 {
			return fmt.Errorf("значення поля budget не може бути відʼємним")
		}
		p.Budget = v
	case "start_date":
		p.StartDate = value
	case "end_date":
		p.EndDate = value
	case "progress":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("некоректне значення для progress: %w", err)
		}
		if v < 0 || v > 100 {
			return fmt.Errorf("значення поля progress має бути в межах 0–100")
		}
		p.Progress = v
	case "documents":
		if value == "null" || value == "" {
			p.Documents = nil
			return nil
		}
		parts := strings.Split(value, ",")
		docs := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				docs = append(docs, trimmed)
			}
		}
		p.Documents = docs
	default:
		return fmt.Errorf("поле %q невідоме", field)
	}
	return nil
}

func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Println(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func Task22() {
	inputPath := filepath.Join("task22", "project.json")
	outputPath := filepath.Join("task22", "result.json")

	data, err := readJson(inputPath)
	if err != nil {
		fmt.Println(err)
		return
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nshow - вивести поточний стан json-обʼєкту")
		fmt.Println("save - зберегти у файл")
		fmt.Println("exit - вийти")
		fmt.Println("Для зміни поля введіть назву серед доступних:")
		fmt.Println("name")
		fmt.Println("location.address, location.city, location.zipcode")
		fmt.Println("contractors.add (додати підрядника)")
		fmt.Println("architect.name, architect.phone, architect.email")
		fmt.Println("budget, start_date, end_date, progress, documents (значення через кому або null)")

		input := readLine(scanner, "Виберіть опцію:")
		switch input {
		case "":
			continue
		case "show":
			b, errShow := json.MarshalIndent(data, "", "  ")
			if errShow != nil {
				fmt.Println("Помилка форматування:", errShow)
				continue
			}
			fmt.Println(string(b))
		case "save":
			if errSave := saveJson(data, outputPath); errSave != nil {
				fmt.Println(errSave)
				return
			}
			fmt.Printf("Збережено у %s\n", outputPath)
			return
		case "exit":
			return
		case "contractors.add":
			name := readLine(scanner, "Назва підрядника: ")
			phone := readLine(scanner, "Телефон: ")
			email := readLine(scanner, "Email: ")

			data.Project.Contractors = append(data.Project.Contractors, contact{
				Name:  name,
				Phone: phone,
				Email: email,
			})
			fmt.Println("Підрядника додано")
		default:
			val := readLine(scanner, fmt.Sprintf("Нове значення для %s: ", input))
			if errUpdate := updateField(&data.Project, input, val); errUpdate != nil {
				fmt.Println("Помилка:", errUpdate)
				continue
			}
			fmt.Println("Поле оновлено")
		}
	}
}
