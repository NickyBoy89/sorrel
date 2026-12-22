package recipes

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/NickyBoy89/sorrel/backend/internal/db"
	"github.com/NickyBoy89/sorrel/backend/internal/httpapi"
)

const (
	defaultRecipeImageDir = "recipe-images"
	maxRecipeImageBytes   = 10 << 20
)

var (
	ErrImageTooLarge    = errors.New("recipe image is too large")
	ErrUnsupportedImage = errors.New("recipe image type is not supported")
)

func recipeImageDirectory() string {
	if directory := strings.TrimSpace(os.Getenv("SORREL_RECIPE_IMAGE_DIR")); directory != "" {
		return directory
	}
	return defaultRecipeImageDir
}

func isRemoteImage(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "data:")
}

func localImagePath(value string) (string, bool) {
	if value == "" || isRemoteImage(value) {
		return "", false
	}
	base := filepath.Base(value)
	if base != value || base == "." || base == ".." {
		return "", false
	}
	return filepath.Join(recipeImageDirectory(), base), true
}

func deleteLocalImage(value string) {
	path, ok := localImagePath(value)
	if !ok {
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("error deleting recipe image", "error", err, "path", path)
	}
}

func (handlers *recipeHandlers) handleRecipeImage(w http.ResponseWriter, r *http.Request) {
	if httpapi.HandlePreflight(w, r) {
		return
	}

	switch r.Method {
	case http.MethodGet:
		handlers.getRecipeImage(w, r)
	case http.MethodPost, http.MethodDelete:
		handlers.memberAuth.RequireMember(http.HandlerFunc(handlers.mutateRecipeImage)).ServeHTTP(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (handlers *recipeHandlers) getRecipeImage(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Could not load the recipe image.", http.StatusInternalServerError)
		return
	}
	if image == nil {
		http.Error(w, "This recipe has no image.", http.StatusNotFound)
		return
	}
	if isRemoteImage(*image) {
		http.Redirect(w, r, *image, http.StatusTemporaryRedirect)
		return
	}

	path, ok := localImagePath(*image)
	if !ok {
		http.Error(w, "This recipe has no image.", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeFile(w, r, path)
}

func (handlers *recipeHandlers) mutateRecipeImage(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handlers.uploadRecipeImage(w, r)
	case http.MethodDelete:
		handlers.removeRecipeImage(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}

func (handlers *recipeHandlers) uploadRecipeImage(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Could not upload the recipe image.", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRecipeImageBytes+(1<<20))
	if err := r.ParseMultipartForm(maxRecipeImageBytes); err != nil {
		http.Error(w, "The image could not be read.", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Choose an image to upload.", http.StatusBadRequest)
		return
	}
	defer file.Close()

	image, err := saveRecipeImage(recipeId, file)
	if err != nil {
		if errors.Is(err, ErrImageTooLarge) {
			http.Error(w, "The image must be 10 MB or smaller.", http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrUnsupportedImage) {
			http.Error(w, "Use a JPEG, PNG, GIF, or WebP image.", http.StatusBadRequest)
			return
		}
		slog.Error("error saving recipe image", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not save the recipe image.", http.StatusInternalServerError)
		return
	}

	if _, err := db.DB.Exec("UPDATE recipes SET image = ? WHERE id = ?", image, recipeId); err != nil {
		deleteLocalImage(image)
		slog.Error("error updating recipe image", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not save the recipe image.", http.StatusInternalServerError)
		return
	}
	if oldImage != nil && *oldImage != image {
		deleteLocalImage(*oldImage)
	}

	recipe, err := FindRecipe(recipeId, db.DB)
	if err != nil {
		slog.Error("error reading recipe after image upload", "error", err, "recipeId", recipeId)
		http.Error(w, "The image was saved, but the recipe could not be read back.", http.StatusInternalServerError)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, recipe)
}

func (handlers *recipeHandlers) removeRecipeImage(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, "Could not remove the recipe image.", http.StatusInternalServerError)
		return
	}

	if _, err := db.DB.Exec("UPDATE recipes SET image = NULL WHERE id = ?", recipeId); err != nil {
		slog.Error("error removing recipe image", "error", err, "recipeId", recipeId)
		http.Error(w, "Could not remove the recipe image.", http.StatusInternalServerError)
		return
	}
	if oldImage != nil {
		deleteLocalImage(*oldImage)
	}
	w.WriteHeader(http.StatusNoContent)
}

func saveRecipeImage(recipeId RecipeId, file io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(file, maxRecipeImageBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxRecipeImageBytes {
		return "", ErrImageTooLarge
	}
	if len(data) == 0 {
		return "", ErrUnsupportedImage
	}

	var extension string
	switch http.DetectContentType(data) {
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	case "image/gif":
		extension = ".gif"
	case "image/webp":
		extension = ".webp"
	default:
		return "", ErrUnsupportedImage
	}

	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	filename := "recipe-" + strconv.FormatInt(int64(recipeId), 10) + "-" + hex.EncodeToString(random) + extension

	directory := recipeImageDirectory()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(directory, filename), data, 0o644); err != nil {
		return "", err
	}
	return filename, nil
}
