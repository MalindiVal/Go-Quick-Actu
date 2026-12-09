package parlement

import (
	"testing"
)

func TestParseTitle(t *testing.T) {
	cases := []struct{ in, bill, stage string }{
		{"l'ensemble de la proposition de loi visant à faciliter la création et le fonctionnement des communes nouvelles (première lecture).",
			"Proposition de loi visant à faciliter la création et le fonctionnement des communes nouvelles", "première lecture"},
		{"l'ensemble du projet de loi de finances de fin de gestion pour 2026 (texte de la commission mixte paritaire).",
			"Projet de loi de finances de fin de gestion pour 2026", "texte de la commission mixte paritaire"},
		{"sur l'ensemble du texte élaboré par la commission mixte paritaire sur le projet de loi de finances de fin de gestion pour 2026",
			"Projet de loi de finances de fin de gestion pour 2026", "texte de la commission mixte paritaire"},
		{"sur l'ensemble de la proposition de loi pour une montagne vivante et souveraine",
			"Proposition de loi pour une montagne vivante et souveraine", ""},
		{"l'ensemble de la proposition de loi organique relative au statut des magistrats (lecture définitive).",
			"Proposition de loi organique relative au statut des magistrats", "lecture définitive"},
	}
	for _, c := range cases {
		bill, stage, ok := parseTitle(c.in)
		if !ok || bill != c.bill || stage != c.stage {
			t.Errorf("parseTitle(%q) = %q, %q, %v\nattendu %q, %q", c.in, bill, stage, ok, c.bill, c.stage)
		}
	}
	for _, in := range []string{
		"l'amendement n° 12 de M. Dupont à l'article 3 du projet de loi de finances pour 2027",
		"l'ensemble de la proposition de résolution visant à faire de l'égalité entre les territoires une priorité",
		"sur l'ensemble de la première partie du projet de loi de finances pour 2027",
		"la motion de rejet préalable, déposée par Mme Mathilde Panot, du projet de loi de finances",
	} {
		if bill, _, ok := parseTitle(in); ok {
			t.Errorf("parseTitle(%q) = %q, attendu : pas un vote sur l'ensemble d'une loi", in, bill)
		}
	}
}

func TestGroupMatchesBothChambers(t *testing.T) {
	an, _, _ := parseTitle("l'ensemble du projet de loi de finances de fin de gestion pour 2026 (texte de la commission mixte paritaire).")
	sen, _, _ := parseTitle("sur l'ensemble du projet de loi de finances de fin de gestion pour 2026")
	laws := group([]Vote{
		{Chamber: Senat, Number: 119, Date: "2026-11-20", bill: sen},
		{Chamber: Assemblee, Number: 10106, Date: "2026-11-24", bill: an},
		{Chamber: Assemblee, Number: 10381, Date: "2026-12-07", bill: "Proposition de loi visant à faciliter la création des communes nouvelles"},
	})
	if len(laws) != 2 {
		t.Fatalf("%d lois, attendu 2", len(laws))
	}
	if laws[0].LastDate != "2026-12-07" {
		t.Errorf("la loi votée en dernier doit venir en premier : %+v", laws[0])
	}
	budget := laws[1]
	if len(budget.Votes) != 2 || budget.Votes[0].Chamber != Senat || budget.LastDate != "2026-11-24" {
		t.Errorf("votes du budget mal regroupés : %+v", budget)
	}
}

func TestLawKeyIgnoresTextNumbers(t *testing.T) {
	an := lawKey("Projet de loi spéciale prévue par l'article 45 de la loi organique du 1er août 2001 relative aux lois de finances")
	sen := lawKey("Projet de loi spéciale prévue par l'article 45 de la loi organique n° 2001-692 du 1er août 2001 relative aux lois de finances")
	if an != sen {
		t.Errorf("clés différentes :\n%q\n%q", an, sen)
	}
}

func TestSearch(t *testing.T) {
	mu.Lock()
	laws = group([]Vote{
		{Chamber: Assemblee, Number: 1, Date: "2026-12-01", bill: "Proposition de loi visant à maintenir les pharmacies existantes dans les communes rurales"},
		{Chamber: Assemblee, Number: 2, Date: "2026-12-02", bill: "Projet de loi de finances pour 2027"},
	})
	mu.Unlock()
	if got := Search("Pharmacies rurales", 5); len(got) != 1 || got[0].Votes[0].Number != 1 {
		t.Errorf("Search(pharmacies rurales) = %+v", got)
	}
	if got := Search("loi de finances", 5); len(got) != 1 || got[0].Votes[0].Number != 2 {
		t.Errorf("Search(loi de finances) = %+v", got)
	}
	if got := Search("pharmacie", 5); len(got) != 1 {
		t.Errorf("Search(pharmacie) doit trouver « pharmacies » : %+v", got)
	}
	if got := Search("inances", 5); len(got) != 0 {
		t.Errorf("Search(inances) ne doit trouver que des débuts de mots : %+v", got)
	}
	if got := Search("", 5); len(got) != 0 {
		t.Errorf("Search vide = %+v", got)
	}
}

func TestPosition(t *testing.T) {
	if position(10, 2, 0) != For || position(1, 5, 0) != Against || position(0, 0, 3) != Abstain || position(2, 2, 0) != Split {
		t.Error("positions majoritaires incorrectes")
	}
}

func TestDecodeMixedEncoding(t *testing.T) {
	// "Sénat" in UTF-8, then "élaboré" in Latin-1.
	in := append([]byte("Le S\xc3\xa9nat "), []byte("\xe9labor\xe9")...)
	if got := decode(in); got != "Le Sénat élaboré" {
		t.Errorf("decode = %q", got)
	}
}

const senatList = `<li class="list-group-item list-group-flush">
<div class="list-group-subtitle">24 novembre 2026</div>
<p class="my-2">
<a href="2026/scr2026-161.html">Scrutin N&deg;161</a>&nbsp;: sur l'ensemble du texte
élaboré par la commission mixte paritaire sur le projet de loi de finances de fin de gestion pour 2026 -
<a href="/dossier-legislatif/pjl25-900.html">consulter le dossier l&eacute;gislatif</a>.
<span class="badge rounded-pill text-bg-success">Adoption</span>
</p>
<p class="my-2">
<a href="2026/scr2026-160.html">Scrutin N&deg;160</a>&nbsp;: sur l'amendement n° 5 à l'article 1er du projet de loi de finances -
<a href="/dossier-legislatif/pjl25-900.html">consulter le dossier l&eacute;gislatif</a>.
<span class="badge rounded-pill text-bg-danger">Rejet</span>
</p>
</li>
<li class="list-group-item list-group-flush">
<div class="list-group-subtitle">1er octobre 2026</div>
<p class="my-2">
<a href="2025/scr2025-90.html">Scrutin N&deg;90</a>&nbsp;: sur l'ensemble du projet de loi de finances pour 2026.
<span class="badge rounded-pill text-bg-success">Adoption</span>
</p>
<p class="my-2">
<a href="2026/scr2026-1.html">Scrutin N&deg;1</a>&nbsp;: sur l'ensemble de la proposition de loi pour une montagne vivante -
<a href="/dossier-legislatif/ppl25-629.html">consulter le dossier l&eacute;gislatif</a>.
<span class="badge rounded-pill text-bg-success">Adoption</span>
</p>
</li>`

func TestParseSenatList(t *testing.T) {
	got := parseSenatList(senatList)
	if len(got) != 3 {
		t.Fatalf("%d scrutins, attendu 3 : %+v", len(got), got)
	}
	if got[1].bill != "Projet de loi de finances pour 2026" {
		t.Errorf("titre sans lien vers le dossier : %q", got[1].bill)
	}
	got = append(got[:1], got[2:]...)
	if got[0].path != "2026/scr2026-161.html" || got[0].number != 161 || got[0].date != "2026-11-24" ||
		got[0].bill != "Projet de loi de finances de fin de gestion pour 2026" || got[0].stage != "texte de la commission mixte paritaire" {
		t.Errorf("premier scrutin : %+v", got[0])
	}
	if got[1].number != 1 || got[1].date != "2026-10-01" || got[1].bill != "Proposition de loi pour une montagne vivante" {
		t.Errorf("second scrutin : %+v", got[1])
	}
}

const senatPage = `<h2 class="card-title">R&eacute;sultat du scrutin</h2>
<p>Le S&eacute;nat a adopt&eacute;</p>
<ul><li><strong>345</strong>
votants</li>
<li><strong>342</strong>
suffrages exprim&eacute;s</li>
<li><strong>231</strong>
pour</li>
<li><strong>111</strong>
contre</li>
</ul>
<ul class="list-inline text-center"><li>Abstention&nbsp;:
<span>3</span></li>
<li>N'ont pas pris part au vote&nbsp;:
<span>3</span></li>
</ul>
<h2>Analyse par groupes politiques</h2>
<h3 class="accordion-title fs-5">Groupe Les R&eacute;publicains&nbsp;:
124<span class="visually-hidden">s&eacute;nateurs</span></h3>
<ul><li><svg></svg>Pour&nbsp;:
<span>123</span></li>
<li><svg></svg>Contre&nbsp;:
<span>0</span></li>
<li><svg></svg>Abstention&nbsp;:
<span>0</span></li>
<li><svg></svg>N'a pas pris part au vote&nbsp;:
<span>1</span></li></ul>
<p>Pour&nbsp;: Mmes Marie-Do Aeschlimann, G&eacute;raldine Amouroux</p>
<h3 class="accordion-title fs-5">Groupe du Rassemblement D&eacute;mocratique et Social Europ&eacute;en&nbsp;:
17<span class="visually-hidden">s&eacute;nateurs</span></h3>
<ul><li>Pour&nbsp;:<span>2</span></li>
<li>Contre&nbsp;:<span>12</span></li>
<li>Abstention&nbsp;:<span>3</span></li></ul>
<h3 class="accordion-title fs-5">S&eacute;nateurs ne figurant sur la liste
d'aucun groupe&nbsp;:
3<span class="visually-hidden">s&eacute;nateurs</span></h3>
<ul><li>Pour&nbsp;:<span>0</span></li>
<li>Contre&nbsp;:<span>3</span></li></ul>`

func TestParseSenatVote(t *testing.T) {
	v, err := parseSenatVote(senatPage)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Adopted || v.Voters != 345 || v.For != 231 || v.Against != 111 || v.Abstention != 3 || v.NonVoting != 3 {
		t.Errorf("résultat : %+v", v)
	}
	if len(v.Groups) != 3 {
		t.Fatalf("%d groupes, attendu 3 : %+v", len(v.Groups), v.Groups)
	}
	lr := v.Groups[0]
	if lr.Name != "Les Républicains" || lr.Short != "LR" || lr.Members != 124 || lr.For != 123 || lr.NonVoting != 1 || lr.Position != For {
		t.Errorf("LR : %+v", lr)
	}
	rdse := v.Groups[1]
	if rdse.Name != "Rassemblement Démocratique et Social Européen" || rdse.Short != "RDSE" || rdse.Against != 12 || rdse.Position != Against {
		t.Errorf("RDSE : %+v", rdse)
	}
	if g := senatGroupName("Groupe Écologiste - Solidarité et Territoires"); g != "Écologiste - Solidarité et Territoires" || senatShort[key(g)] != "GEST" {
		t.Errorf("groupe écologiste : %q", g)
	}
	if ni := v.Groups[2]; ni.Name != "Non inscrits" || ni.Members != 3 || ni.Against != 3 {
		t.Errorf("non inscrits : %+v", ni)
	}

	rejected, err := parseSenatVote(`Le S&eacute;nat n'a pas adopt&eacute; 300 votants 100 pour 200 contre <h2>Analyse par groupes politiques</h2> Groupe Union Centriste : 60 sénateurs Pour : 0 Contre : 60`)
	if err != nil || rejected.Adopted {
		t.Errorf("rejet : %+v, %v", rejected, err)
	}
}
