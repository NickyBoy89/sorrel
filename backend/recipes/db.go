package recipes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/NickyBoy89/sorrel/backend/internal/db"
)

// InitializedDb creates the recipe tables and applies the additive migrations
// needed by older databases.
func InitializedDb(database *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS recipes(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL DEFAULT 'Unnamed Recipe',
			description TEXT,
			color TEXT,
			yield TEXT,
			active_time TEXT,
			total_time TEXT,
			image TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS recipe_ingredients(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			recipe_id INTEGER NOT NULL,
			ingredient_id INTEGER NOT NULL,
			quantity TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '[]',
			position INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY(recipe_id) REFERENCES recipes(id),
			FOREIGN KEY(ingredient_id) REFERENCES ingredients(id)
		);`,
		`CREATE TABLE IF NOT EXISTS recipe_step(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			recipe_id INTEGER NOT NULL,
			section TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			sequence_number INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY(recipe_id) REFERENCES recipes(id)
		);`,
	}

	for _, statement := range statements {
		if _, err := database.Exec(statement); err != nil {
			return err
		}
	}

	columns := []struct {
		table      string
		name       string
		definition string
	}{
		{"recipes", "description", "TEXT"},
		{"recipes", "color", "TEXT"},
		{"recipes", "yield", "TEXT"},
		{"recipes", "active_time", "TEXT"},
		{"recipes", "total_time", "TEXT"},
		{"recipes", "image", "TEXT"},
		{"recipe_ingredients", "quantity", "TEXT NOT NULL DEFAULT ''"},
		{"recipe_ingredients", "notes", "TEXT NOT NULL DEFAULT '[]'"},
		{"recipe_ingredients", "position", "INTEGER NOT NULL DEFAULT 0"},
		{"recipe_step", "section", "TEXT NOT NULL DEFAULT ''"},
		{"recipe_step", "content", "TEXT NOT NULL DEFAULT ''"},
		{"recipe_step", "sequence_number", "INTEGER NOT NULL DEFAULT 0"},
	}

	for _, column := range columns {
		if err := ensureColumn(database, column.table, column.name, column.definition); err != nil {
			return err
		}
	}

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_recipe_ingredients_recipe ON recipe_ingredients(recipe_id);`,
		`CREATE INDEX IF NOT EXISTS idx_recipe_step_recipe ON recipe_step(recipe_id);`,
	}
	for _, statement := range indexes {
		if _, err := database.Exec(statement); err != nil {
			return err
		}
	}

	return nil
}

func ensureColumn(database *sql.DB, tableName, columnName, definition string) error {
	rows, err := database.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull int
		var defaultValue any
		var primaryKey int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if name == columnName {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = database.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, columnName, definition))
	return err
}

func ListRecipes(database db.DatabaseLike) ([]RecipeSummary, error) {
	rows, err := database.Query(`
		SELECT
			r.id,
			r.name,
			COALESCE(r.description, ''),
			COALESCE(r.active_time, ''),
			COALESCE(r.total_time, ''),
			r.image,
			(SELECT COUNT(*) FROM recipe_ingredients ri WHERE ri.recipe_id = r.id)
		FROM recipes r
		ORDER BY r.name COLLATE NOCASE, r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	recipes := []RecipeSummary{}
	for rows.Next() {
		var recipe RecipeSummary
		var image sql.NullString
		if err := rows.Scan(
			&recipe.Id,
			&recipe.Name,
			&recipe.Description,
			&recipe.ActiveTime,
			&recipe.TotalTime,
			&image,
			&recipe.IngredientCount,
		); err != nil {
			return nil, err
		}
		recipe.Image = nullableString(image)
		recipes = append(recipes, recipe)
	}
	return recipes, rows.Err()
}

func FindRecipe(recipeId RecipeId, database db.DatabaseLike) (Recipe, error) {
	recipe := Recipe{
		Id:          recipeId,
		Ingredients: []RecipeIngredient{},
		Steps:       []RecipeStepSection{},
	}

	var image sql.NullString
	if err := database.QueryRow(
		`SELECT name, COALESCE(description, ''), COALESCE(active_time, ''), COALESCE(total_time, ''), image
		 FROM recipes WHERE id = ?`,
		recipeId,
	).Scan(&recipe.Name, &recipe.Description, &recipe.ActiveTime, &recipe.TotalTime, &image); err != nil {
		return recipe, err
	}
	recipe.Image = nullableString(image)

	ingredientRows, err := database.Query(`
		SELECT ingredients.name, COALESCE(recipe_ingredients.quantity, ''), COALESCE(recipe_ingredients.notes, '[]')
		FROM recipe_ingredients
		INNER JOIN ingredients ON ingredients.id = recipe_ingredients.ingredient_id
		WHERE recipe_ingredients.recipe_id = ?
		ORDER BY recipe_ingredients.position, recipe_ingredients.id`, recipeId)
	if err != nil {
		return recipe, err
	}
	defer ingredientRows.Close()

	for ingredientRows.Next() {
		var ingredient RecipeIngredient
		var notes string
		if err := ingredientRows.Scan(&ingredient.Name, &ingredient.Quantity, &notes); err != nil {
			return recipe, err
		}
		decoded, err := decodeNotes(notes)
		if err != nil {
			return recipe, err
		}
		ingredient.Notes = decoded
		recipe.Ingredients = append(recipe.Ingredients, ingredient)
	}
	if err := ingredientRows.Err(); err != nil {
		return recipe, err
	}

	stepRows, err := database.Query(`
		SELECT COALESCE(section, ''), COALESCE(content, '')
		FROM recipe_step
		WHERE recipe_id = ?
		ORDER BY sequence_number, id`, recipeId)
	if err != nil {
		return recipe, err
	}
	defer stepRows.Close()

	sectionIndexes := map[string]int{}
	for stepRows.Next() {
		var section, content string
		if err := stepRows.Scan(&section, &content); err != nil {
			return recipe, err
		}
		content = strings.TrimSpace(content)
		if content == "" {
			continue
		}
		section = strings.TrimSpace(section)
		if section == "" {
			section = "Steps"
		}

		index, ok := sectionIndexes[section]
		if !ok {
			index = len(recipe.Steps)
			sectionIndexes[section] = index
			recipe.Steps = append(recipe.Steps, RecipeStepSection{Section: section, Steps: []string{}})
		}
		recipe.Steps[index].Steps = append(recipe.Steps[index].Steps, content)
	}
	if err := stepRows.Err(); err != nil {
		return recipe, err
	}

	return recipe, nil
}

func FindRecipeImage(recipeId RecipeId, database db.DatabaseLike) (*string, error) {
	var image sql.NullString
	if err := database.QueryRow("SELECT image FROM recipes WHERE id = ?", recipeId).Scan(&image); err != nil {
		return nil, err
	}
	return nullableString(image), nil
}

func InsertRecipe(input RecipeInput, tx *sql.Tx) (RecipeId, error) {
	result, err := tx.Exec(
		`INSERT INTO recipes (name, description, active_time, total_time, image)
		 VALUES (?, ?, ?, ?, ?)`,
		input.Name,
		input.Description,
		input.ActiveTime,
		input.TotalTime,
		input.Image,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	recipeId := RecipeId(id)

	if err := insertRecipeChildren(recipeId, input, tx); err != nil {
		return 0, err
	}
	return recipeId, nil
}

func UpdateRecipe(recipeId RecipeId, input RecipeInput, tx *sql.Tx) error {
	result, err := tx.Exec(
		`UPDATE recipes
		 SET name = ?, description = ?, active_time = ?, total_time = ?, image = ?
		 WHERE id = ?`,
		input.Name,
		input.Description,
		input.ActiveTime,
		input.TotalTime,
		input.Image,
		recipeId,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	if _, err := tx.Exec("DELETE FROM recipe_ingredients WHERE recipe_id = ?", recipeId); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM recipe_step WHERE recipe_id = ?", recipeId); err != nil {
		return err
	}

	return insertRecipeChildren(recipeId, input, tx)
}

func DeleteRecipe(recipeId RecipeId, tx *sql.Tx) error {
	if _, err := tx.Exec("DELETE FROM recipe_ingredients WHERE recipe_id = ?", recipeId); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM recipe_step WHERE recipe_id = ?", recipeId); err != nil {
		return err
	}
	result, err := tx.Exec("DELETE FROM recipes WHERE id = ?", recipeId)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func insertRecipeChildren(recipeId RecipeId, input RecipeInput, tx *sql.Tx) error {
	for position, ingredient := range input.Ingredients {
		ingredientId, err := FindOrCreateIngredient(tx, ingredient.Name)
		if err != nil {
			return err
		}
		notes, err := encodeNotes(ingredient.Notes)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO recipe_ingredients (recipe_id, ingredient_id, quantity, notes, position)
			 VALUES (?, ?, ?, ?, ?)`,
			recipeId,
			ingredientId,
			ingredient.Quantity,
			notes,
			position,
		); err != nil {
			return err
		}
	}

	sequence := 0
	for _, section := range input.Steps {
		for _, step := range section.Steps {
			if _, err := tx.Exec(
				`INSERT INTO recipe_step (recipe_id, section, content, sequence_number)
				 VALUES (?, ?, ?, ?)`,
				recipeId,
				section.Section,
				step,
				sequence,
			); err != nil {
				return err
			}
			sequence++
		}
	}
	return nil
}

func FindOrCreateIngredient(tx *sql.Tx, name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("ingredient name is required")
	}

	var id int64
	err := tx.QueryRow(
		`SELECT id FROM ingredients WHERE lower(trim(name)) = lower(?) ORDER BY id LIMIT 1`,
		name,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	result, err := tx.Exec("INSERT INTO ingredients (name) VALUES (?)", name)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	trimmed := strings.TrimSpace(value.String)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func encodeNotes(notes []string) (string, error) {
	if notes == nil {
		notes = []string{}
	}
	encoded, err := json.Marshal(notes)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func decodeNotes(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{}, nil
	}
	notes := []string{}
	if err := json.Unmarshal([]byte(value), &notes); err != nil {
		return nil, err
	}
	return notes, nil
}
