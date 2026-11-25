package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// --- Learned recipes (Guides tab) ------------------------------------------
//
// The addon scans C_TradeSkillUI (GetProfessionSpells + GetRecipeInfo) →
// recipesJSON in SavedVariables → the helper POSTs it here. The website
// compares those spell IDs against the static recipe facts in
// web/src/recipes.js: "you know 47 of Alchemy's 186 recipes — here's what's
// left and where to learn it."

type recipeIn struct {
	Name  string `json:"name" binding:"required"`
	Realm string `json:"realm"`
	IDs   []int  `json:"ids"`
}

// upsertRecipes stores the caller's learned recipe spell IDs (token route).
func upsertRecipes(c *gin.Context, db *sql.DB) {
	var in recipeIn
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(in.IDs) > 5000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too many recipes"})
		return
	}
	body, _ := json.Marshal(in.IDs)
	_, err := db.Exec(`
		INSERT INTO learned_recipes (name, realm, body, updated_at) VALUES (?, ?, ?, datetime('now'))
		ON CONFLICT (name, realm) DO UPDATE SET
			body = excluded.body, updated_at = datetime('now')`,
		in.Name, in.Realm, string(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "ids": len(in.IDs)})
}

// recipesHandler serves a character's learned recipe IDs.
// Query: ?name=First — the website passes the selected roster character.
func recipesHandler(c *gin.Context, db *sql.DB) {
	name := c.Query("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	var body string
	var updatedAt string
	err := db.QueryRow(`SELECT body, updated_at FROM learned_recipes WHERE name = ?`, name).
		Scan(&body, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusOK, gin.H{"name": name, "ids": []int{}, "updated_at": ""})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var ids []int
	if body != "" {
		_ = json.Unmarshal([]byte(body), &ids)
	}
	if ids == nil {
		ids = []int{}
	}
	c.JSON(http.StatusOK, gin.H{"name": name, "ids": ids, "updated_at": updatedAt})
}