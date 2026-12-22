package recipes

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/NickyBoy89/sorrel/backend/internal/db"
	"github.com/NickyBoy89/sorrel/backend/internal/httpapi"
	"github.com/NickyBoy89/sorrel/backend/internal/middleware"
)

type RecipeId int64

type RecipeIngredient struct {
	Name     string   `json:"name"`
	Quantity string   `json:"quantity"`
	Notes    []string `json:"notes"`
}

type RecipeStepSection struct {
	Section string   `json:"section"`
	Steps   []string `json:"steps"`
}

type Recipe struct {
	Id          RecipeId            `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	ActiveTime  string              `json:"active_time"`
	TotalTime   string              `json:"total_time"`
	Image       *string             `json:"image"`
	Ingredients []RecipeIngredient  `json:"ingredients"`
	Steps       []RecipeStepSection `json:"steps"`
}

type RecipeSummary struct {
	Id              RecipeId `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	ActiveTime      string   `json:"active_time"`
	TotalTime       string   `json:"total_time"`
	Image           *string  `json:"image"`
	IngredientCount int      `json:"ingredient_count"`
}

type RecipeInput struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	ActiveTime  string              `json:"active_time"`
	TotalTime   string              `json:"total_time"`
	Image       *string             `json:"image"`
	Ingredients []RecipeIngredient  `json:"ingredients"`
	Steps       []RecipeStepSection `json:"steps"`
}

type RecipeExport struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	ActiveTime  string              `json:"active_time"`
	TotalTime   string              `json:"total_time"`
	Image       *string             `json:"image,omitempty"`
	Ingredients []RecipeIngredient  `json:"ingredients"`
	Steps       []RecipeStepSection `json:"steps"`
}

type recipeHandlers struct {
	memberAuth middleware.MemberAuthMiddleware
}

func RegisterHandlers(mux *http.ServeMux, memberAuth middleware.MemberAuthMiddleware) {
	handlers := &recipeHandlers{memberAuth: memberAuth}

	mux.HandleFunc("/api/v1/recipes", handlers.handleRecipes)
	mux.HandleFunc("/api/v1/recipes/export", memberAuth.RequireMember(http.HandlerFunc(handlers.handleExportAllRecipes)))
	mux.HandleFunc("/api/v1/recipes/import", memberAuth.RequireMember(http.HandlerFunc(handlers.handleImportRecipes)))
	mux.HandleFunc("/api/v1/recipes/{id}", handlers.handleRecipe)
	mux.HandleFunc("/api/v1/recipes/{id}/image", handlers.handleRecipeImage)
	mux.HandleFunc("/api/v1/recipes/{id}/export", memberAuth.RequireMember(http.HandlerFunc(handlers.handleExportRecipe)))
	mux.HandleFunc("/api/v1/recipes/{id}/pdf", memberAuth.RequireMember(http.HandlerFunc(handlers.handleRecipePDF)))
}

func (input *RecipeInput) Normalize() error {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return errors.New("recipe name is required")
	}
	if len([]rune(input.Name)) > 200 {
		return errors.New("recipe name must be 200 characters or fewer")
	}

	input.Description = strings.TrimSpace(input.Description)
	if len([]rune(input.Description)) > 5000 {
		return errors.New("recipe description must be 5000 characters or fewer")
	}
	input.ActiveTime = strings.TrimSpace(input.ActiveTime)
	input.TotalTime = strings.TrimSpace(input.TotalTime)
	if len([]rune(input.ActiveTime)) > 100 || len([]rune(input.TotalTime)) > 100 {
		return errors.New("recipe times must be 100 characters or fewer")
	}
	if input.Image != nil {
		image := strings.TrimSpace(*input.Image)
		if image == "" {
			input.Image = nil
		} else {
			input.Image = &image
		}
	}

	if len(input.Ingredients) > 500 {
		return errors.New("a recipe can have at most 500 ingredients")
	}
	ingredients := make([]RecipeIngredient, 0, len(input.Ingredients))
	for _, ingredient := range input.Ingredients {
		ingredient.Name = strings.TrimSpace(ingredient.Name)
		if ingredient.Name == "" {
			return errors.New("each ingredient needs a name")
		}
		if len([]rune(ingredient.Name)) > 200 {
			return errors.New("ingredient names must be 200 characters or fewer")
		}
		ingredient.Quantity = strings.TrimSpace(ingredient.Quantity)
		if len([]rune(ingredient.Quantity)) > 200 {
			return errors.New("ingredient quantities must be 200 characters or fewer")
		}

		notes := make([]string, 0, len(ingredient.Notes))
		for _, note := range ingredient.Notes {
			note = strings.TrimSpace(note)
			if note == "" {
				continue
			}
			if len([]rune(note)) > 1000 {
				return errors.New("ingredient notes must be 1000 characters or fewer")
			}
			notes = append(notes, note)
		}
		ingredient.Notes = notes
		ingredients = append(ingredients, ingredient)
	}
	input.Ingredients = ingredients

	if len(input.Steps) > 100 {
		return errors.New("a recipe can have at most 100 step sections")
	}
	sections := make([]RecipeStepSection, 0, len(input.Steps))
	totalSteps := 0
	for _, section := range input.Steps {
		section.Section = strings.TrimSpace(section.Section)
		if section.Section == "" {
			section.Section = "Steps"
		}
		if len([]rune(section.Section)) > 200 {
			return errors.New("step section titles must be 200 characters or fewer")
		}

		steps := make([]string, 0, len(section.Steps))
		for _, step := range section.Steps {
			step = strings.TrimSpace(step)
			if step == "" {
				continue
			}
			if len([]rune(step)) > 10000 {
				return errors.New("recipe steps must be 10000 characters or fewer")
			}
			steps = append(steps, step)
			totalSteps++
		}
		if len(steps) == 0 {
			continue
		}
		section.Steps = steps
		sections = append(sections, section)
	}
	if totalSteps > 2000 {
		return errors.New("a recipe can have at most 2000 steps")
	}
	input.Steps = sections

	return nil
}

func (handlers *recipeHandlers) handleRecipes(w http.ResponseWriter, r *http.Request) {
	if httpapi.HandlePreflight(w, r) {
		return
	}

	switch r.Method {
	case http.MethodGet:
		recipes, err := ListRecipes(db.DB)
		if err != nil {
			slog.Error("error listing recipes", "error", err)
			http.Error(w, "Could not load recipes.", http.StatusInternalServerError)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, recipes)
	case http.MethodPost:
		handlers.memberAuth.RequireMember(http.HandlerFunc(handlers.createRecipe)).ServeHTTP(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (handlers *recipeHandlers) createRecipe(w http.ResponseWriter, r *http.Request) {
	input, err := decodeRecipeInput(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := input.Normalize(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		slog.Error("error beginning recipe transaction", "error", err)
		http.Error(w, "Could not create the recipe.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	recipeId, err := InsertRecipe(input, tx)
	if err != nil {
		slog.Error("error creating recipe", "error", err)
		http.Error(w, "Could not create the recipe.", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		slog.Error("error committing recipe", "error", err)
		http.Error(w, "Could not create the recipe.", http.StatusInternalServerError)
		return
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		slog.Error("error reading created recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "The recipe was created, but could not be read back.", http.StatusInternalServerError)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, recipe)
}

func (handlers *recipeHandlers) handleRecipe(w http.ResponseWriter, r *http.Request) {
	if httpapi.HandlePreflight(w, r) {
		return
	}

	switch r.Method {
	case http.MethodGet:
		handlers.getRecipe(w, r)
	case http.MethodPut, http.MethodPatch, http.MethodDelete:
		handlers.memberAuth.RequireMember(http.HandlerFunc(handlers.mutateRecipe)).ServeHTTP(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (handlers *recipeHandlers) getRecipe(w http.ResponseWriter, r *http.Request) {
	recipeId, err := recipeIdFromRequest(r)
	if err != nil {
		http.Error(w, "Invalid recipe id.", http.StatusBadRequest)
		return
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error reading recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not load the recipe.", http.StatusInternalServerError)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, recipe)
}

func (handlers *recipeHandlers) mutateRecipe(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		handlers.updateRecipe(w, r)
	case http.MethodDelete:
		handlers.deleteRecipe(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (handlers *recipeHandlers) updateRecipe(w http.ResponseWriter, r *http.Request) {
	recipeId, err := recipeIdFromRequest(r)
	if err != nil {
		http.Error(w, "Invalid recipe id.", http.StatusBadRequest)
		return
	}

	oldImage, err := FindRecipeImage(recipeId, db.DB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error reading recipe image", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not update the recipe.", http.StatusInternalServerError)
		return
	}

	input, err := decodeRecipeInput(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := input.Normalize(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		slog.Error("error beginning recipe transaction", "error", err)
		http.Error(w, "Could not update the recipe.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	if err := UpdateRecipe(recipeId, input, tx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error updating recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not update the recipe.", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		slog.Error("error committing recipe update", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not update the recipe.", http.StatusInternalServerError)
		return
	}

	if oldImage != nil && (input.Image == nil || *input.Image != *oldImage) {
		deleteLocalImage(*oldImage)
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		slog.Error("error reading updated recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "The recipe was updated, but could not be read back.", http.StatusInternalServerError)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, recipe)
}

func (handlers *recipeHandlers) deleteRecipe(w http.ResponseWriter, r *http.Request) {
	recipeId, err := recipeIdFromRequest(r)
	if err != nil {
		http.Error(w, "Invalid recipe id.", http.StatusBadRequest)
		return
	}

	image, err := FindRecipeImage(recipeId, db.DB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error reading recipe image", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not delete the recipe.", http.StatusInternalServerError)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil {
		slog.Error("error beginning recipe transaction", "error", err)
		http.Error(w, "Could not delete the recipe.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	if err := DeleteRecipe(recipeId, tx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error deleting recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not delete the recipe.", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		slog.Error("error committing recipe deletion", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not delete the recipe.", http.StatusInternalServerError)
		return
	}

	if image != nil {
		deleteLocalImage(*image)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (handlers *recipeHandlers) handleExportRecipe(w http.ResponseWriter, r *http.Request) {
	recipeId, err := recipeIdFromRequest(r)
	if err != nil {
		http.Error(w, "Invalid recipe id.", http.StatusBadRequest)
		return
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error exporting recipe", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not export the recipe.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, attachmentFilename(recipe.Name, ".json")))
	httpapi.WriteJSON(w, http.StatusOK, exportRecipe(recipe))
}

func (handlers *recipeHandlers) handleExportAllRecipes(w http.ResponseWriter, r *http.Request) {
	summaries, err := ListRecipes(db.DB)
	if err != nil {
		slog.Error("error listing recipes for export", "error", err)
		http.Error(w, "Could not export recipes.", http.StatusInternalServerError)
		return
	}

	exported := make([]RecipeExport, 0, len(summaries))
	for _, summary := range summaries {
		recipe, err := FindRecipe(summary.Id, db.DB)
		if err != nil {
			slog.Error("error reading recipe for export", "error", err, "recipeId", summary.Id)
			http.Error(w, "Could not export recipes.", http.StatusInternalServerError)
			return
		}
		exported = append(exported, exportRecipe(recipe))
	}

	w.Header().Set("Content-Disposition", `attachment; filename="recipes.json"`)
	httpapi.WriteJSON(w, http.StatusOK, exported)
}

func (handlers *recipeHandlers) handleImportRecipes(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
	if err != nil {
		http.Error(w, "The import file is too large.", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	inputs, err := decodeRecipeImport(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(inputs) == 0 {
		http.Error(w, "No recipes were found in the import file.", http.StatusBadRequest)
		return
	}

	for index := range inputs {
		if err := inputs[index].Normalize(); err != nil {
			http.Error(w, fmt.Sprintf("Recipe %d: %s", index+1, err), http.StatusBadRequest)
			return
		}
	}

	tx, err := db.DB.Begin()
	if err != nil {
		slog.Error("error beginning recipe import transaction", "error", err)
		http.Error(w, "Could not import recipes.", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	created := make([]RecipeSummary, 0, len(inputs))
	for _, input := range inputs {
		recipeId, err := InsertRecipe(input, tx)
		if err != nil {
			slog.Error("error importing recipe", "error", err)
			http.Error(w, "Could not import recipes.", http.StatusInternalServerError)
			return
		}
		created = append(created, RecipeSummary{
			Id:              recipeId,
			Name:            input.Name,
			Description:     input.Description,
			ActiveTime:      input.ActiveTime,
			TotalTime:       input.TotalTime,
			Image:           input.Image,
			IngredientCount: len(input.Ingredients),
		})
	}
	if err := tx.Commit(); err != nil {
		slog.Error("error committing recipe import", "error", err)
		http.Error(w, "Could not import recipes.", http.StatusInternalServerError)
		return
	}

	httpapi.WriteJSON(w, http.StatusCreated, created)
}

func (handlers *recipeHandlers) handleRecipePDF(w http.ResponseWriter, r *http.Request) {
	recipeId, err := recipeIdFromRequest(r)
	if err != nil {
		http.Error(w, "Invalid recipe id.", http.StatusBadRequest)
		return
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "That recipe could not be found.", http.StatusNotFound)
			return
		}
		slog.Error("error reading recipe for PDF", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not export the recipe.", http.StatusInternalServerError)
		return
	}

	pdf, err := generateRecipePDF(recipe)
	if err != nil {
		if errors.Is(err, ErrTypstUnavailable) {
			http.Error(w, "PDF export requires typst to be installed on the server.", http.StatusServiceUnavailable)
			return
		}
		slog.Error("error generating recipe PDF", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not generate the PDF.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, attachmentFilename(recipe.Name, ".pdf")))
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(pdf); err != nil {
		slog.Error("error writing recipe PDF", "error", err, "recipeId", recipeId)
	}
}

func decodeRecipeInput(w http.ResponseWriter, r *http.Request) (RecipeInput, error) {
	var input RecipeInput
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return input, fmt.Errorf("the recipe could not be read: %w", err)
	}
	return input, nil
}

func decodeRecipeImport(body []byte) ([]RecipeInput, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil, errors.New("the import file is empty")
	}

	if trimmed[0] == '[' {
		var inputs []RecipeInput
		if err := json.Unmarshal(trimmed, &inputs); err != nil {
			return nil, fmt.Errorf("the recipe list could not be read: %w", err)
		}
		return inputs, nil
	}

	var input RecipeInput
	if err := json.Unmarshal(trimmed, &input); err != nil {
		return nil, fmt.Errorf("the recipe could not be read: %w", err)
	}
	return []RecipeInput{input}, nil
}

func recipeIdFromRequest(r *http.Request) (RecipeId, error) {
	value, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || value <= 0 {
		return 0, errors.New("invalid recipe id")
	}
	return RecipeId(value), nil
}

func exportRecipe(recipe Recipe) RecipeExport {
	return RecipeExport{
		Name:        recipe.Name,
		Description: recipe.Description,
		ActiveTime:  recipe.ActiveTime,
		TotalTime:   recipe.TotalTime,
		Image:       recipe.Image,
		Ingredients: recipe.Ingredients,
		Steps:       recipe.Steps,
	}
}

func attachmentFilename(name, extension string) string {
	var builder strings.Builder
	lastWasDash := false
	for _, character := range strings.ToLower(strings.TrimSpace(name)) {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') {
			builder.WriteRune(character)
			lastWasDash = false
			continue
		}
		if !lastWasDash {
			builder.WriteByte('-')
			lastWasDash = true
		}
	}

	filename := strings.Trim(builder.String(), "-")
	if filename == "" {
		filename = "recipe"
	}
	return filename + extension
}
