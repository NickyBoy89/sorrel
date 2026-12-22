package recipes

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	grocerylists "github.com/NickyBoy89/sorrel/backend/grocery_lists"
	"github.com/NickyBoy89/sorrel/backend/internal/db"
	"github.com/NickyBoy89/sorrel/backend/internal/middleware"
	"github.com/NickyBoy89/sorrel/backend/internal/testutils"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func recipeTestInit(database *sql.DB) error {
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		display_name TEXT NOT NULL DEFAULT '',
		first_name TEXT NOT NULL DEFAULT '',
		last_name TEXT NOT NULL DEFAULT '',
		is_admin INTEGER NOT NULL DEFAULT 0,
		enrollment_status TEXT NOT NULL DEFAULT 'active',
		consent_accepted_at TIMESTAMP
	); CREATE TABLE IF NOT EXISTS sessions(
		token TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`); err != nil {
		return err
	}
	if err := grocerylists.InitializeDB(database); err != nil {
		return err
	}
	return InitializedDb(database)
}

func newRecipeTestServer(t *testing.T, memberAuth middleware.MemberAuthMiddleware) *testutils.MockFramework {
	t.Helper()
	t.Setenv("SORREL_RECIPE_IMAGE_DIR", t.TempDir())

	framework, err := testutils.NewMockFramework(
		func(mux *http.ServeMux, _ middleware.AuthMiddleware) {
			RegisterHandlers(mux, memberAuth)
		},
		recipeTestInit,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := framework.Close(); err != nil {
			t.Logf("error closing recipe test server: %v", err)
		}
	})
	return framework
}

func jsonBody(t *testing.T, value any) io.Reader {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(encoded)
}

func decodeBody[T any](t *testing.T, response *http.Response, expectedStatus int) T {
	t.Helper()
	defer response.Body.Close()
	if response.StatusCode != expectedStatus {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d: %s", expectedStatus, response.StatusCode, string(body))
	}
	var decoded T
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func createRecipe(t *testing.T, framework *testutils.MockFramework, input RecipeInput) Recipe {
	t.Helper()
	response := framework.Request(t, http.MethodPost, "/api/v1/recipes", jsonBody(t, input))
	return decodeBody[Recipe](t, response, http.StatusCreated)
}

func sampleRecipeInput() RecipeInput {
	return RecipeInput{
		Name:        "Castella",
		Description: "Taiwanese-style fluffy soufflé cake",
		ActiveTime:  "1 hour",
		TotalTime:   "2 ½ hours",
		Ingredients: []RecipeIngredient{
			{Name: "Egg", Quantity: "7 large", Notes: []string{"Warmed to room temperature"}},
			{Name: "Milk", Quantity: "115g"},
			{Name: "Egg", Quantity: "2", Notes: []string{"Separated"}},
		},
		Steps: []RecipeStepSection{
			{Section: "Butter + milk", Steps: []string{"Melt the butter.", "Remove from the heat."}},
			{Section: "Cake assembly", Steps: []string{"Pour into a tray.", "Bake at 350° until set."}},
		},
	}
}

func TestRecipeCRUD(t *testing.T) {
	framework := newRecipeTestServer(t, &middleware.NoMemberAuth{})

	created := createRecipe(t, framework, sampleRecipeInput())
	if created.Id <= 0 {
		t.Fatal("expected recipe id")
	}
	if len(created.Ingredients) != 3 {
		t.Fatalf("expected 3 ingredients, got %d", len(created.Ingredients))
	}
	if created.Ingredients[0].Name != "Egg" || created.Ingredients[0].Quantity != "7 large" {
		t.Fatalf("unexpected ingredient: %+v", created.Ingredients[0])
	}
	if len(created.Ingredients[0].Notes) != 1 || created.Ingredients[0].Notes[0] != "Warmed to room temperature" {
		t.Fatalf("unexpected notes: %+v", created.Ingredients[0].Notes)
	}
	if len(created.Steps) != 2 || created.Steps[0].Section != "Butter + milk" || len(created.Steps[0].Steps) != 2 {
		t.Fatalf("unexpected steps: %+v", created.Steps)
	}

	var eggCount int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM ingredients WHERE lower(name) = 'egg'").Scan(&eggCount); err != nil {
		t.Fatal(err)
	}
	if eggCount != 1 {
		t.Fatalf("expected duplicate recipe ingredients to share one library ingredient, got %d", eggCount)
	}

	response := framework.Get(t, "/api/v1/recipes")
	summaries := decodeBody[[]RecipeSummary](t, response, http.StatusOK)
	if len(summaries) != 1 || summaries[0].IngredientCount != 3 {
		t.Fatalf("unexpected summaries: %+v", summaries)
	}

	detailResponse := framework.Get(t, "/api/v1/recipes/1")
	detail := decodeBody[Recipe](t, detailResponse, http.StatusOK)
	if detail.Name != "Castella" || len(detail.Steps) != 2 {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	update := RecipeInput{
		Name:        "Castella (Updated)",
		Description: "A new description",
		ActiveTime:  "45 minutes",
		TotalTime:   "2 hours",
		Ingredients: []RecipeIngredient{{Name: "Bread flour", Quantity: "115g"}},
		Steps:       []RecipeStepSection{{Section: "", Steps: []string{"Sift the flour."}}},
	}
	updateResponse := framework.Request(t, http.MethodPut, "/api/v1/recipes/1", jsonBody(t, update))
	updated := decodeBody[Recipe](t, updateResponse, http.StatusOK)
	if updated.Name != "Castella (Updated)" || len(updated.Ingredients) != 1 || len(updated.Steps) != 1 {
		t.Fatalf("unexpected updated recipe: %+v", updated)
	}
	if updated.Steps[0].Section != "Steps" {
		t.Fatalf("expected default section, got %q", updated.Steps[0].Section)
	}

	var oldLinks int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM recipe_ingredients WHERE recipe_id = 1").Scan(&oldLinks); err != nil {
		t.Fatal(err)
	}
	if oldLinks != 1 {
		t.Fatalf("expected old ingredient links to be replaced, got %d", oldLinks)
	}

	deleteResponse := framework.Request(t, http.MethodDelete, "/api/v1/recipes/1", nil)
	if deleteResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", deleteResponse.StatusCode)
	}
	deleteResponse.Body.Close()

	missingResponse := framework.Get(t, "/api/v1/recipes/1")
	if missingResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", missingResponse.StatusCode)
	}
	missingResponse.Body.Close()
}

func TestRecipeExportAndImport(t *testing.T) {
	framework := newRecipeTestServer(t, &middleware.NoMemberAuth{})

	created := createRecipe(t, framework, sampleRecipeInput())

	exportResponse := framework.Get(t, "/api/v1/recipes/1/export")
	var exported map[string]any
	exported = decodeBody[map[string]any](t, exportResponse, http.StatusOK)
	if _, hasId := exported["id"]; hasId {
		t.Fatal("export should not include an internal id")
	}
	if exported["name"] != "Castella" {
		t.Fatalf("unexpected export name: %v", exported["name"])
	}

	exportedRecipe := exportRecipe(created)
	importPayload := []RecipeExport{exportedRecipe, {
		Name:        "Simple toast",
		Ingredients: []RecipeIngredient{{Name: "Bread", Quantity: "2 slices"}},
		Steps:       []RecipeStepSection{{Section: "Toast", Steps: []string{"Toast the bread."}}},
	}}
	importResponse := framework.Request(t, http.MethodPost, "/api/v1/recipes/import", jsonBody(t, importPayload))
	createdSummaries := decodeBody[[]RecipeSummary](t, importResponse, http.StatusCreated)
	if len(createdSummaries) != 2 {
		t.Fatalf("expected 2 imported recipes, got %d", len(createdSummaries))
	}

	listResponse := framework.Get(t, "/api/v1/recipes")
	summaries := decodeBody[[]RecipeSummary](t, listResponse, http.StatusOK)
	if len(summaries) != 3 {
		t.Fatalf("expected 3 recipes, got %d", len(summaries))
	}

	exportAllResponse := framework.Get(t, "/api/v1/recipes/export")
	exportedAll := decodeBody[[]RecipeExport](t, exportAllResponse, http.StatusOK)
	if len(exportedAll) != 3 {
		t.Fatalf("expected 3 exported recipes, got %d", len(exportedAll))
	}

	badResponse := framework.Request(t, http.MethodPost, "/api/v1/recipes/import", bytes.NewBufferString(`[{"name":""}]`))
	if badResponse.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid import, got %d", badResponse.StatusCode)
	}
	badResponse.Body.Close()
}

func TestRecipeImageUploadServeAndDelete(t *testing.T) {
	framework := newRecipeTestServer(t, &middleware.NoMemberAuth{})
	createRecipe(t, framework, sampleRecipeInput())

	// Minimal valid 1x1 PNG.
	png := testPNG(t)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "castella.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request, err := http.NewRequest(http.MethodPost, "http://localhost:9031/api/v1/recipes/1/image", &body)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := framework.LocalAPIRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	uploaded := decodeBody[Recipe](t, response, http.StatusOK)
	if uploaded.Image == nil || !strings.HasSuffix(*uploaded.Image, ".png") {
		t.Fatalf("expected png image path, got %+v", uploaded.Image)
	}

	imageResponse := framework.Get(t, "/api/v1/recipes/1/image")
	imageBody, err := io.ReadAll(imageResponse.Body)
	imageResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if imageResponse.StatusCode != http.StatusOK || !bytes.Equal(imageBody, png) {
		t.Fatalf("expected uploaded image to be served, status=%d", imageResponse.StatusCode)
	}

	deleteResponse := framework.Request(t, http.MethodDelete, "/api/v1/recipes/1/image", nil)
	if deleteResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 removing image, got %d", deleteResponse.StatusCode)
	}
	deleteResponse.Body.Close()

	missingResponse := framework.Get(t, "/api/v1/recipes/1/image")
	if missingResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after removing image, got %d", missingResponse.StatusCode)
	}
	missingResponse.Body.Close()
}

func TestRecipeMemberAuthentication(t *testing.T) {
	framework := newRecipeTestServer(t, &middleware.SessionMemberAuth{})

	if _, err := db.DB.Exec("INSERT INTO users (id, first_name, last_name, enrollment_status) VALUES (1, 'Test', 'Member', 'active')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec("INSERT INTO sessions (token, user_id) VALUES ('valid-token', 1)"); err != nil {
		t.Fatal(err)
	}

	unauthorized := framework.Request(t, http.MethodPost, "/api/v1/recipes", jsonBody(t, sampleRecipeInput()))
	if unauthorized.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without session, got %d", unauthorized.StatusCode)
	}
	unauthorized.Body.Close()

	request, err := http.NewRequest(http.MethodPost, "http://localhost:9031/api/v1/recipes", jsonBody(t, sampleRecipeInput()))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer valid-token")
	authorized, err := framework.LocalAPIRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	created := decodeBody[Recipe](t, authorized, http.StatusCreated)
	if created.Name != "Castella" {
		t.Fatalf("unexpected created recipe: %+v", created)
	}

	if _, err := db.DB.Exec("UPDATE users SET enrollment_status = 'paused' WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	pausedRequest, err := http.NewRequest(http.MethodPost, "http://localhost:9031/api/v1/recipes", jsonBody(t, sampleRecipeInput()))
	if err != nil {
		t.Fatal(err)
	}
	pausedRequest.Header.Set("Authorization", "Bearer valid-token")
	pausedResponse, err := framework.LocalAPIRequest(pausedRequest)
	if err != nil {
		t.Fatal(err)
	}
	if pausedResponse.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for paused member, got %d", pausedResponse.StatusCode)
	}
	pausedResponse.Body.Close()

	publicResponse := framework.Get(t, "/api/v1/recipes")
	if publicResponse.StatusCode != http.StatusOK {
		t.Fatalf("expected public recipe list, got %d", publicResponse.StatusCode)
	}
	publicResponse.Body.Close()
}

func TestInitializedDbMigratesLegacySchema(t *testing.T) {
	database, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	legacySchema := `
		CREATE TABLE ingredients (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, category TEXT);
		CREATE TABLE recipes (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, color TEXT);
		CREATE TABLE recipe_ingredients (id INTEGER PRIMARY KEY AUTOINCREMENT, recipe_id INTEGER NOT NULL, ingredient_id INTEGER NOT NULL);
		CREATE TABLE recipe_step (id INTEGER PRIMARY KEY AUTOINCREMENT, recipe_id INTEGER NOT NULL, sequence_number INTEGER NOT NULL);
		INSERT INTO ingredients (id, name) VALUES (1, 'Egg');
		INSERT INTO recipes (id, name, color) VALUES (1, 'Old cake', '#ffffff');
		INSERT INTO recipe_ingredients (recipe_id, ingredient_id) VALUES (1, 1);
	`
	if _, err := database.Exec(legacySchema); err != nil {
		t.Fatal(err)
	}

	if err := InitializedDb(database); err != nil {
		t.Fatal(err)
	}

	recipe, err := FindRecipe(1, database)
	if err != nil {
		t.Fatal(err)
	}
	if recipe.Name != "Old cake" {
		t.Fatalf("unexpected migrated name: %q", recipe.Name)
	}
	if len(recipe.Ingredients) != 1 || recipe.Ingredients[0].Name != "Egg" || recipe.Ingredients[0].Quantity != "" {
		t.Fatalf("unexpected migrated ingredients: %+v", recipe.Ingredients)
	}
	if len(recipe.Steps) != 0 {
		t.Fatalf("unexpected migrated steps: %+v", recipe.Steps)
	}
}

func TestBuildTypstSourceEscapesContent(t *testing.T) {
	recipe := Recipe{
		Name:        `Castella "special" \ # [test]`,
		Description: "Line one\nLine two",
		Ingredients: []RecipeIngredient{{Name: "Egg", Quantity: "2", Notes: []string{`note "quoted" \ end`}}},
		Steps:       []RecipeStepSection{{Section: "Mix [carefully]", Steps: []string{"Stir #1."}}},
	}
	source := buildTypstSource(recipe, "")
	if !strings.Contains(source, `#text(size: 26pt, weight: "bold", "Castella \"special\" \\ # [test]")`) {
		t.Fatalf("recipe name was not escaped safely:\n%s", source)
	}
	if !strings.Contains(source, `"Line one Line two"`) {
		t.Fatalf("newlines were not normalised:\n%s", source)
	}
	if !strings.Contains(source, `"Mix [carefully]"`) {
		t.Fatalf("section title was not escaped safely:\n%s", source)
	}
}

func TestGenerateRecipePDF(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst is not installed")
	}
	directory := t.TempDir()
	t.Setenv("SORREL_RECIPE_IMAGE_DIR", directory)
	if err := os.WriteFile(filepath.Join(directory, "castella.png"), testPNG(t), 0o644); err != nil {
		t.Fatal(err)
	}
	image := "castella.png"
	recipe := Recipe{
		Name:        "Castella",
		Description: "Taiwanese-style fluffy soufflé cake",
		ActiveTime:  "1 hour",
		TotalTime:   "2 ½ hours",
		Image:       &image,
		Ingredients: []RecipeIngredient{{Name: "Egg", Quantity: "7 large", Notes: []string{"Warmed"}}},
		Steps:       []RecipeStepSection{{Section: "Butter + milk", Steps: []string{"Melt the butter."}}},
	}
	pdf, err := generateRecipePDF(recipe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatalf("generated output is not a PDF: %q", pdf[:min(16, len(pdf))])
	}
}
