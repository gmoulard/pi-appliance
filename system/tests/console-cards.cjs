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

// Usage : node console-cards.cjs <adresse de la console> <compte> <mot de passe>
// (lancé par console-cards-test.sh).
const fs = require("fs");
const { chromium } = require("playwright");

const [base, name, password] = process.argv.slice(2);
let failures = 0;

function check(label, ok, detail = "") {
  if (ok) {
    console.log(`ok     ${label}`);
  } else {
    failures += 1;
    console.log(`ÉCHEC  ${label}${detail ? ` : ${detail}` : ""}`);
  }
}

// Sans « #twoFactorOffer » : la double authentification n'est plus proposée
// au premier administrateur, celui de ce test (TODO-2.101, 2026-12-04).
const PI_CARDS = [
  "#updatesBox", "#versionsBox", "#piNow", "#nameForm", "#mobileBox", "#storageCard", "#backupBox", "#spaceBox",
  "a[href='diagnostic']", "#piHistory", "#internetAddressSection", "#accessSection",
  "#mailSection", "#alertsSection", "#accountsSection", "#accountSection",
];

async function shown(page, selector) {
  return page.evaluate((s) => {
    const node = document.querySelector(s);
    return Boolean(node) && node.getClientRects().length > 0;
  }, selector);
}

async function open(browser, clock, viewport = { width: 1000, height: 900 }, routes = async () => {}) {
  const context = await browser.newContext({ locale: "fr-FR", viewport });
  const login = await context.request.post(`${base}api/login`, { headers: { "X-Pi-Appliance": "1" }, data: { name, password } });
  if (!login.ok()) throw new Error(`connexion refusée : ${login.status()}`);
  const page = await context.newPage();
  page.on("pageerror", (error) => check("pas d'erreur JavaScript", false, error.message));
  if (clock) await page.clock.install();
  await routes(page);
  await page.goto(base);
  await page.waitForFunction(() => document.querySelector("#updatesState").textContent !== ""
    && document.querySelectorAll("#catalog > li").length > 2, undefined, { timeout: 15000 });
  await page.waitForTimeout(300);
  return page;
}

async function choose(page, bar, label) {
  await page.click(`#${bar} button:text-is("${label}")`);
  await page.waitForTimeout(150);
}

(async () => {
  const browser = await chromium.launch();
  try {
    const page = await open(browser, false);
    for (const selector of PI_CARDS) {
      check(`Mon Pi, à l'ouverture : ${selector}`, await shown(page, selector));
    }
    check("Mises à jour : correctif de sécurité annoncé", (await page.textContent("#updatesState")).includes("correctif de sécurité"));

    const untagged = await page.evaluate(() => [...document.querySelectorAll("main [data-theme]")]
      .filter((node) => node.tagName !== "P" && !node.querySelector(":scope > .app-tags li, :scope > .fold > summary > .app-tags li"))
      .map((node) => node.id || node.className));
    check("Mon Pi : chaque case montre ses thèmes", untagged.length === 0, untagged.join(", "));
    const updateTags = await page.$$eval("#updatesBox > h3 + .app-tags li", (nodes) => nodes.map((node) => node.textContent));
    check("Mises à jour : étiquette « Interne » sous le titre", updateTags.join("|") === "Interne", updateTags.join(", "));
    const shared = await page.evaluate(() => [...document.querySelectorAll("main [data-theme]")]
      .filter((node) => node.dataset.theme.split(" ").length !== 1).map((node) => node.id || node.tagName));
    check("Mon Pi : un seul thème par case", shared.length === 0, shared.join(", "));

    await choose(page, "tileKinds", "Mon Pi");
    const cameraTags = await page.$$eval("#catalog > li .card-head h3", (nodes) => {
      const h3 = nodes.find((node) => node.textContent === "Caméra et timelapse");
      const list = h3 && h3.nextElementSibling;
      return list && list.matches(".app-tags") ? [...list.children].map((node) => node.textContent) : [];
    });
    check("Caméra : étiquette « Maison » sous le titre", cameraTags.includes("Maison"), cameraTags.join(", "));
    const serviceTags = await page.$$eval("#services > li .card-head h3 + .app-tags li", (nodes) => nodes.map((node) => node.textContent));
    check("service camera : étiquette « Maison » sous le titre", serviceTags.includes("Maison"), serviceTags.join(", "));
    const catalog =await (await page.context().request.get(`${base}api/catalog`)).json();
    for (const app of catalog.apps) {
      const visible = await page.evaluate((title) => [...document.querySelectorAll("#catalog > li h3")]
        .some((h3) => h3.textContent === title && h3.getClientRects().length > 0), app.name);
      check(`tout affiché : carte « ${app.name} » de la marketplace`, visible);
    }
    const titles = await page.$$eval("#catalog > li:not([hidden]) h3", (nodes) => nodes.map((node) => node.textContent));
    const last = titles.pop();
    const sorted = [...titles].sort((a, b) => a.localeCompare(b, "fr", { sensitivity: "base" }));
    check("marketplace par ordre alphabétique", titles.join("|") === sorted.join("|"), titles.join(", "));
    check("marketplace : « Docker Compose libre » en dernier", last === "Docker Compose libre", last);
    for (const selector of [...PI_CARDS, "#servicesSection", "#catalogSection"]) {
      check(`tout affiché : ${selector}`, await shown(page, selector));
    }

    await choose(page, "tileKinds", "Mon Pi");
    const themes = await page.$$eval("#tileTags button", (buttons) => buttons.map((button) => button.textContent));
    check("thèmes de Mon Pi proposés", themes.length >= 7, themes.join(", "));
    for (const theme of themes) {
      await choose(page, "tileTags", theme);
      const missing = await page.evaluate((label) => {
        const ids = { "État": "etat", "Réseaux": "reseaux", "Appli mobile": "appli-mobile", "Stockage SD/DD": "stockage", "Interne": "interne", "Compte": "compte", "E-mail": "email", "OpenID": "openid" };
        return [...document.querySelectorAll("main [data-theme]")]
          .filter((node) => !node.hidden && !node.closest("[hidden]") && node.dataset.theme.split(" ").includes(ids[label]))
          .filter((node) => node.getClientRects().length === 0)
          .map((node) => node.id || node.tagName);
      }, theme);
      check(`thème « ${theme} » : ses cartes affichées`, missing.length === 0, missing.join(", "));
      check(`thème « ${theme} » : carte « Mises à jour »`, (await shown(page, "#updatesBox")) === (theme === "Interne"));
      await choose(page, "tileTags", theme);
    }
    await page.context().close();

    // Disposition de « Mon Pi » : plusieurs colonnes sur grand écran, une sur
    // téléphone, sans débordement ; cartes rares repliées, ouvertes quand
    // elles servent (copie d'une carte SD en cours).
    const top = (p, selector) => p.evaluate((s) => Math.round(document.querySelector(s).getBoundingClientRect().top), selector);
    const left = (p, selector) => p.evaluate((s) => Math.round(document.querySelector(s).getBoundingClientRect().left), selector);
    let sdcard = { image: null, cards: [] };
    const sdcardRoute = async (p) => p.route("**/api/sdcard", (route) => route.fulfill({ json: sdcard }));
    const wide = await open(browser, false, { width: 1440, height: 900 }, sdcardRoute);
    const etat = '#piSection > .card[data-theme="etat"]';
    check("grand écran : « Mises à jour » et « État » côte à côte",
      (await top(wide, "#updatesBox")) === (await top(wide, etat)) && (await left(wide, "#updatesBox")) < (await left(wide, etat)));
    check("grand écran : « Stockage » en une seule carte sur toute la largeur",
      (await wide.evaluate(() => ["#spaceBox", "#storageBox", "#backupBox", "#sdcardBox"].every((s) => document.querySelector(s).closest("#storageCard"))))
      && (await wide.evaluate(() => Math.round(document.querySelector("#storageCard").getBoundingClientRect().width) === Math.round(document.querySelector("#piSection").getBoundingClientRect().width))));
    check("grand écran : « Adresse sur internet » et « Accès depuis internet » côte à côte",
      (await top(wide, "#internetAddressSection")) === (await top(wide, "#accessSection")));
    check("carte SD : carte affichée, repliée", (await shown(wide, "#sdcardBox")) && !(await wide.$eval("#sdcardFold", (node) => node.open)));
    const sdTags = await wide.$$eval("#storageCard > .app-tags li", (nodes) => nodes.map((node) => node.textContent));
    check("Stockage : étiquette « Stockage SD/DD » sous le titre", sdTags.join("|") === "Stockage SD/DD", sdTags.join(", "));
    check("Autres Pi de la maison : replié", !(await wide.$eval("#relayFold", (node) => node.open)));
    sdcard = { job: { state: "writing", percent: 40, version: "0.2.7", device: "sda", model: "Lecteur", size: 32000000000 } };
    await wide.context().close();
    const copying = await open(browser, false, { width: 1440, height: 900 }, sdcardRoute);
    await copying.waitForFunction(() => document.getElementById("sdcardFold").open, undefined, { timeout: 5000 }).catch(() => {});
    check("carte SD : copie en cours, carte ouverte", await copying.$eval("#sdcardFold", (node) => node.open));
    await copying.context().close();
    const phone = await open(browser, false, { width: 360, height: 800 });
    check("téléphone : une seule colonne", (await left(phone, "#updatesBox")) === (await left(phone, "#storageCard")));
    const overflow = await phone.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    check("téléphone : rien ne déborde sur le côté", overflow <= 0, `${overflow} px`);
    await phone.context().close();

    // Cockpit (essai sur un vrai Pi du 2026-12-03) : pas installé, dans la
    // Marketplace seulement ; installé, dans « Mes services » seulement, avec
    // « Ouvrir Cockpit », qui peut l'ouvrir et « Désinstaller ».
    const where = (p) => p.evaluate(() => document.getElementById("cockpitBox").parentElement.id);
    const inServices = () => document.getElementById("cockpitBox").parentElement.id === "services";
    const inCatalog = () => document.getElementById("cockpitBox").parentElement.id === "catalog";
    const cockpitLoaded = () => document.getElementById("cockpitState").textContent !== "";
    // Choix de la barre du haut gardé d'une ouverture à l'autre : tout montrer.
    const showAll = async (p) => {
      for (const label of await p.$$eval("#tileKinds button[aria-pressed='true'], #tileTags button[aria-pressed='true']",
        (buttons) => buttons.map((button) => button.textContent))) {
        await p.click(`button[aria-pressed='true']:text-is("${label}")`);
        await p.waitForTimeout(150);
      }
    };
    const before = await open(browser, false);
    await before.waitForFunction(cockpitLoaded, undefined, { timeout: 15000 }).catch(() => {});
    await showAll(before);
    check("Cockpit pas installé : dans la Marketplace", (await where(before)) === "catalog", await where(before));
    check("Cockpit pas installé : « Installer Cockpit »", await shown(before, "#cockpitInstall"));
    before.on("dialog", (dialog) => dialog.accept());
    await before.click("#cockpitInstall");
    await before.waitForFunction(inServices, undefined, { timeout: 15000 }).catch(() => {});
    check("Cockpit installé depuis la console : passé dans « Mes services »", (await where(before)) === "services", await where(before));
    await before.context().close();
    fs.writeFileSync(process.env.COCKPIT_FLAG, "");
    const after = await open(browser, false);
    await after.waitForFunction(inServices, undefined, { timeout: 15000 }).catch(() => {});
    await showAll(after);
    check("Cockpit installé : dans « Mes services »", (await where(after)) === "services", await where(after));
    check("Cockpit installé : plus dans la Marketplace",
      !(await after.$$eval("#catalog > li h3", (nodes) => nodes.some((node) => node.textContent === "Cockpit"))));
    check("Cockpit installé : pas « Installer Cockpit »", !(await shown(after, "#cockpitInstall")));
    for (const selector of ["#cockpitOpen", "#cockpitRemove", "#cockpitAccess"]) {
      check(`Cockpit installé : ${selector}`, await shown(after, selector));
    }
    const services = await after.$$eval("#services > li .card-head h3", (nodes) => nodes.map((node) => node.textContent));
    const sortedServices = [...services].sort((a, b) => a.localeCompare(b, "fr", { sensitivity: "base" }));
    check("Mes services par ordre alphabétique, Cockpit compris", services.length === 2 && services.join("|") === sortedServices.join("|"), services.join(", "));
    check("Mes services : pas « Aucun service »", !(await shown(after, "#noServices")));
    after.on("dialog", (dialog) => dialog.accept());
    await after.click("#cockpitRemove");
    await after.waitForFunction(inCatalog, undefined, { timeout: 15000 }).catch(() => {});
    check("Cockpit désinstallé : revenu dans la Marketplace", (await where(after)) === "catalog", await where(after));
    const titlesAfter = await after.$$eval("#catalog > li:not([hidden]) h3", (nodes) => nodes.map((node) => node.textContent));
    check("Cockpit désinstallé : « Docker Compose libre » toujours en dernier", titlesAfter.pop() === "Docker Compose libre", titlesAfter.join(", "));
    const titlesSorted = [...titlesAfter].sort((a, b) => a.localeCompare(b, "fr", { sensitivity: "base" }));
    check("Cockpit désinstallé : marketplace par ordre alphabétique", titlesAfter.join("|") === titlesSorted.join("|"), titlesAfter.join(", "));
    await after.context().close();

    const failing = await open(browser, true);
    await failing.route("**/api/updates", (route) => route.fulfill({ status: 502, body: "Bad Gateway" }));
    await failing.route("**/api/system", (route) => route.fulfill({ status: 502, body: "Bad Gateway" }));
    await failing.click("#updatesCheck");
    await failing.clock.fastForward(61000);
    await failing.waitForTimeout(300);
    check("console injoignable : carte « Mises à jour » gardée", await shown(failing, "#updatesBox"));
    check("console injoignable : « Mon Pi » gardé", await shown(failing, "#piSection"));
    check("console injoignable : c'est dit", (await failing.textContent("#updatesState")).includes("ne répond pas"));
    await failing.unroute("**/api/updates");
    await failing.unroute("**/api/system");
    await failing.clock.fastForward(61000);
    await failing.waitForTimeout(500);
    check("console revenue : carte « Mises à jour » à jour", (await failing.textContent("#updatesState")).includes("correctif de sécurité"));
    await failing.context().close();
  } finally {
    await browser.close();
  }
  console.log(failures === 0 ? "Toutes les cartes attendues sont affichées." : `${failures} échec(s).`);
  process.exit(failures === 0 ? 0 : 1);
})().catch((error) => {
  console.error(error);
  process.exit(1);
});
