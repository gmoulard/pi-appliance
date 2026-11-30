// This file is part of pi-appliance <https://github.com/gmoulard/pi-appliance>.
// Copyright (c) 2026 Guillaume Moulard.
//
// Licensed under the Creative Commons Attribution-NonCommercial-NoDerivatives
// 4.0 International License (CC BY-NC-ND 4.0), with the additional permissions
// of the LICENSE file at the root of the project: this file may be shared and
// integrated into another project unmodified, keeping this notice and a link to
// the project; modified versions may only be published to propose them to the
// official repository. Commercial use requires a separate licence from the
// author: guillaume@moulard.org.
//
// See <https://creativecommons.org/licenses/by-nc-nd/4.0/> and the LICENSE file.

// Pied de page (docs/_includes/version.html) : dates dans la langue de la
// page (attribut lang de <html>, TODO-5.11) à l'heure de Paris, date exacte du commit et dernière version publiée (ou étiquette) lues dans
// l'API GitHub. Sans réseau, le texte construit par GitHub Pages reste.
(() => {
  const box = document.getElementById("build-info");
  if (!box) return;
  const repo = box.dataset.repo;
  const sha = box.dataset.commit;
  const api = `https://api.github.com/repos/${repo}`;
  const field = (name) => box.querySelector(`[data-field="${name}"]`);
  const locale = document.documentElement.lang || "fr";
  const du = box.dataset.du ?? ", du ";
  const paris = box.dataset.heureParis ?? "(heure de Paris)";

  const dateTime = new Intl.DateTimeFormat(locale, {
    dateStyle: "long", timeStyle: "short", timeZone: "Europe/Paris",
  });
  const dateOnly = new Intl.DateTimeFormat(locale, {
    dateStyle: "long", timeZone: "Europe/Paris",
  });
  const show = (el, iso, withTime) => {
    const date = new Date(iso);
    if (!el || Number.isNaN(date.getTime())) return;
    el.setAttribute("datetime", date.toISOString());
    el.title = date.toISOString();
    el.textContent = withTime
      ? `${dateTime.format(date)} ${paris}`
      : dateOnly.format(date);
  };

  // Réponses gardées le temps de la visite : l'API GitHub limite à
  // 60 requêtes par heure sans compte.
  const get = async (path) => {
    const key = `pi-appliance:${path}`;
    try {
      const kept = sessionStorage.getItem(key);
      if (kept) return JSON.parse(kept);
    } catch { /* stockage indisponible */ }
    const response = await fetch(api + path, { headers: { Accept: "application/vnd.github+json" } });
    if (!response.ok) throw new Error(`${response.status} ${path}`);
    const data = await response.json();
    try { sessionStorage.setItem(key, JSON.stringify(data)); } catch { /* idem */ }
    return data;
  };
  const commitDate = async (ref) => (await get(`/commits/${ref}`)).commit.committer.date;

  show(field("commit-date"), field("commit-date")?.getAttribute("datetime"), true);
  show(field("version-date"), field("version-date")?.getAttribute("datetime"), false);

  if (sha) {
    commitDate(sha).then((iso) => show(field("commit-date"), iso, true)).catch(() => {});
  }

  const showVersion = (name, iso) => {
    field("version").textContent = name;
    let time = field("version-date");
    if (time?.tagName !== "TIME") {
      time = document.createElement("time");
      time.dataset.field = "version-date";
      field("version-date").replaceWith(du, time);
    }
    show(time, iso, false);
  };

  // GitHub Pages fige la version publiée au moment de la construction :
  // une version sortie juste après le dernier commit du site n'y figure
  // pas. On relit donc toujours la dernière version publiée, et à défaut
  // (aucune GitHub Release) la dernière étiquette v… du dépôt.
  get("/releases/latest")
    .then((release) => showVersion(release.tag_name, release.published_at))
    .catch(() => get("/tags?per_page=100").then(async (tags) => {
      const tag = tags.find((t) => /^v\d/.test(t.name));
      if (!tag) return;
      showVersion(tag.name, await commitDate(tag.commit.sha));
    }))
    .catch(() => {});
})();
