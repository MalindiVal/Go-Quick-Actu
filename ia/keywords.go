package ia

import (
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// KeywordCategories are the kinds a keyword can belong to.
var KeywordCategories = []string{
	"Personnalité", "Lieu", "Institution", "Entreprise", "Média", "Équipe", "Mouvement",
	"Affaire", "Événement", "Loi", "Fonction", "Œuvre", "Produit", "Thème",
}

const keywordCategoryGuide = `   - Personnalité : une personne réelle, désignée par son nom
   - Lieu : pays, région, ville, bâtiment, site
   - Institution : organisme public ou international, parlement,
     gouvernement, tribunal, armée, police (Sénat, ONU, Conseil d'État)
   - Entreprise : société commerciale, banque, industriel
   - Média : journal, chaîne, radio, site d'information
   - Équipe : club ou sélection sportive
   - Mouvement : parti politique, syndicat, association, courant d'idées,
     mouvement social
   - Affaire : affaire judiciaire, scandale ou enquête qui porte un nom
     (« affaire Dreyfus »)
   - Événement : fait daté ou rendez-vous (élection, guerre, catastrophe,
     compétition, festival, fête)
   - Loi : texte de loi, traité, article ou procédure juridique ou
     parlementaire (49.3, motion de censure)
   - Fonction : métier, titre ou poste (Premier ministre, juge, maire)
   - Œuvre : film, série, émission, livre, chanson, jeu vidéo portant un titre
   - Produit : objet, marque de produit, appareil, logiciel, médicament
   - Thème : sujet général ou notion (budget, justice, santé publique,
     intelligence artificielle), et tout ce qui n'entre pas ailleurs
`

// KeywordToClassify is a keyword, with what an encyclopedia says of it
// (possibly nothing) and excerpts of articles that use it.
type KeywordToClassify struct {
	Keyword    string
	Definition string
	Excerpts   []string
}

// KeywordClass is the model's reading of a keyword.
type KeywordClass struct {
	// Category is one of KeywordCategories, or "".
	Category string
	// SameSense tells whether the definition given is about what the
	// articles call by that keyword, and not a namesake.
	SameSense bool
}

// ClassifyKeywords categorizes keywords in a single model call. It does
// not ask for definitions: a small local model makes up facts about
// people and parties. The result maps the index of a keyword to its
// class; a keyword the model skipped is absent.
func ClassifyKeywords(keywords []KeywordToClassify) (map[int]KeywordClass, error) {
	if len(keywords) == 0 {
		return nil, nil
	}

	var b strings.Builder
	b.WriteString(`
Tu classes les mots-clés d'un site d'actualité. Chaque mot-clé numéroté
ci-dessous est suivi d'une définition d'encyclopédie (parfois absente) et
d'extraits d'articles qui l'emploient. Pour chacun :
1. "category" : sa catégorie, avec exactement un de ces noms :
` + keywordCategoryGuide + `2. "same" : true si la définition parle bien de ce que les articles
   désignent par ce mot-clé, false si elle parle d'autre chose (homonyme).

Réponds UNIQUEMENT en JSON valide au format :
{"keywords": [{"id": 1, "category": "Lieu", "same": true}]}

Mots-clés :
`)
	for i, k := range keywords {
		definition := k.Definition
		if definition == "" {
			definition = "(absente)"
		}
		fmt.Fprintf(&b, "%d. %s\n   Définition : %s\n", i+1, k.Keyword, definition)
		for _, e := range k.Excerpts {
			fmt.Fprintf(&b, "   Extrait : %s\n", e)
		}
	}

	var parsed struct {
		Keywords []struct {
			ID       int    `json:"id"`
			Category string `json:"category"`
			Same     bool   `json:"same"`
		} `json:"keywords"`
	}
	if err := askWithFallback(5*time.Minute, b.String(), 4096, anthropic.BetaOutputConfigEffortLow, &parsed); err != nil {
		return nil, err
	}

	out := make(map[int]KeywordClass, len(keywords))
	for _, k := range parsed.Keywords {
		if k.ID >= 1 && k.ID <= len(keywords) {
			out[k.ID-1] = KeywordClass{Category: normalizeCategory(k.Category), SameSense: k.Same}
		}
	}
	return out, nil
}

var categoryFolder = strings.NewReplacer("é", "e", "É", "e", "è", "e", "Œ", "oe", "œ", "oe", "nn", "n")

// normalizeCategory returns the known category written as raw, whatever
// its case, accents or double n; "" if there is none.
func normalizeCategory(raw string) string {
	fold := func(s string) string { return strings.ToLower(categoryFolder.Replace(strings.TrimSpace(s))) }
	for _, c := range KeywordCategories {
		if fold(c) == fold(raw) {
			return c
		}
	}
	return ""
}
