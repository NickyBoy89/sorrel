-- name: GetRecipe :one
SELECT * FROM recipes WHERE id = ?;

-- name: GetRecipeIngredients :many
SELECT * FROM recipe_ingredients WHERE recipe_id = ? ORDER BY position, id;

-- name: GetRecipeSteps :many
SELECT * FROM recipe_step WHERE recipe_id = ? ORDER BY sequence_number, id;

-- name: FindRecipes :many
SELECT * FROM recipes ORDER BY name COLLATE NOCASE, id;
