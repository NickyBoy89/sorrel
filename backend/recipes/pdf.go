package recipes

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var ErrTypstUnavailable = errors.New("typst is not available")

func generateRecipePDF(recipe Recipe) ([]byte, error) {
	if _, err := exec.LookPath("typst"); err != nil {
		return nil, ErrTypstUnavailable
	}

	workspace, err := os.MkdirTemp("", "sorrel-recipe-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(workspace)

	imageFile := copyRecipeImageForTypst(recipe, workspace)
	source := buildTypstSource(recipe, imageFile)

	inputPath := filepath.Join(workspace, "recipe.typ")
	outputPath := filepath.Join(workspace, "recipe.pdf")
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "typst", "compile", "--root", workspace, inputPath, outputPath)
	output, err := command.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("typst compile failed: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return os.ReadFile(outputPath)
}

func copyRecipeImageForTypst(recipe Recipe, workspace string) string {
	if recipe.Image == nil {
		return ""
	}
	sourcePath, ok := localImagePath(*recipe.Image)
	if !ok {
		return ""
	}

	extension := strings.ToLower(filepath.Ext(sourcePath))
	switch extension {
	case ".png", ".jpg", ".jpeg", ".gif":
	default:
		return ""
	}

	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return ""
	}
	filename := "image" + extension
	if err := os.WriteFile(filepath.Join(workspace, filename), data, 0o644); err != nil {
		return ""
	}
	return filename
}

func buildTypstSource(recipe Recipe, imageFile string) string {
	var builder strings.Builder
	builder.WriteString("#set page(width: 210mm, height: 297mm, margin: 18mm)\n")
	builder.WriteString("#set text(size: 11pt)\n")

	writeTypstText(&builder, `size: 26pt, weight: "bold", `+typstString(recipe.Name))
	builder.WriteString("#v(4pt)\n")

	if recipe.Description != "" {
		writeTypstText(&builder, `style: "italic", `+typstString(recipe.Description))
		builder.WriteString("#v(8pt)\n")
	}

	if recipe.ActiveTime != "" {
		builder.WriteString(`#text(weight: "bold", ` + typstString("Active time: ") + ")")
		builder.WriteString("#text(" + typstString(recipe.ActiveTime) + ")\n")
	}
	if recipe.TotalTime != "" {
		builder.WriteString(`#text(weight: "bold", ` + typstString("Total time: ") + ")")
		builder.WriteString("#text(" + typstString(recipe.TotalTime) + ")\n")
	}

	if imageFile != "" {
		builder.WriteString("#v(8pt)\n")
		builder.WriteString("#image(" + typstString(imageFile) + `, width: 100%, height: 70mm, fit: "cover")` + "\n")
	}

	builder.WriteString("#v(10pt)\n")
	builder.WriteString(`#text(size: 15pt, weight: "bold", "Ingredients")` + "\n")
	builder.WriteString("#v(4pt)\n")
	if len(recipe.Ingredients) == 0 {
		writeTypstText(&builder, typstString("No ingredients listed."))
	} else {
		for _, ingredient := range recipe.Ingredients {
			line := ingredient.Name
			if ingredient.Quantity != "" {
				line += " - " + ingredient.Quantity
			}
			writeTypstText(&builder, typstString(line))
			builder.WriteString("#linebreak()\n")
			for _, note := range ingredient.Notes {
				writeTypstText(&builder, `size: 9pt, style: "italic", `+typstString("  "+note))
				builder.WriteString("#linebreak()\n")
			}
		}
	}

	builder.WriteString("#v(10pt)\n")
	builder.WriteString(`#text(size: 15pt, weight: "bold", "Steps")` + "\n")
	builder.WriteString("#v(4pt)\n")
	if len(recipe.Steps) == 0 {
		writeTypstText(&builder, typstString("No steps listed."))
	} else {
		for _, section := range recipe.Steps {
			builder.WriteString("#v(6pt)\n")
			writeTypstText(&builder, `size: 12pt, weight: "bold", `+typstString(section.Section))
			builder.WriteString("#v(2pt)\n")
			for index, step := range section.Steps {
				line := fmt.Sprintf("%d. %s", index+1, step)
				writeTypstText(&builder, typstString(line))
			}
		}
	}

	return builder.String()
}

func writeTypstText(builder *strings.Builder, args string) {
	builder.WriteString("#text(")
	builder.WriteString(args)
	builder.WriteString(")\n")
}

func typstString(value string) string {
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\r", " ",
		"\n", " ",
		"\t", " ",
	).Replace(value)
	return `"` + escaped + `"`
}
