# The .decktheme file

Status: draft, version 1. Not implemented yet.

A theme is the look of a deck: a CSS file in the dialect of
[Themes](themes.md), and the pictures and fonts it uses. A `.decktheme`
file is a theme in one file, to install, share and put into a deck: a ZIP
archive with a `theme.md` that says what the theme is, the `theme.css`
with the styles, and the media.

As for decks, the same files in a folder, not zipped, are a theme too: the
**folder form**. It is the form for making a theme and for version control,
and the form a theme has inside a [`.deck` file](deck-file.md).

A single CSS file is still a theme, as it always was (the **simple form**):
a theme with only styles, whose pictures and fonts lie next to it. This
page is about the package; [Themes](themes.md) describes the CSS.

The extension is `.decktheme`, not `.theme`: Windows uses `.theme` for
its desktop themes and opens them in Settings.

- [An example](#an-example)
- [The archive](#the-archive)
- [theme.md](#thememd)
- [theme.css and the other CSS files](#themecss-and-the-other-css-files)
- [Media](#media)
- [The thumbnail and the sample](#the-thumbnail-and-the-sample)
- [Where themes live](#where-themes-live)
- [Themes in a deck](#themes-in-a-deck)
- [Versions](#versions)
- [Safety](#safety)
- [The model in Go](#the-model-in-go)

## An example

```text
brand.decktheme
├── mimetype
├── theme.md
├── theme.css
├── layouts.css
├── thumbnail.png
├── sample.md
├── media/
│   ├── logo.svg
│   └── title-background.jpg
└── fonts/
    ├── Inter-Regular.ttf
    └── Inter-Bold.ttf
```

`theme.md`:

```markdown
---
name: brand
title: Maussoft brand
version: 1.2.0
author: Maussoft B.V.
license: CC-BY-4.0
---

The house style of Maussoft: Inter on white, the logo at the bottom right,
and a photo behind the title slide.

Use `layout: big-number` for a slide with one figure.
```

`theme.css`:

```css
@import "default";
@import "layouts.css";

@font-face { font-family: "Inter"; src: url(fonts/Inter-Regular.ttf); }
@font-face { font-family: "Inter"; src: url(fonts/Inter-Bold.ttf); }

@slide { --accent: #c2410c; --font: "Inter", "Segoe UI", sans-serif; }

.logo { content: url(media/logo.svg); left: 1120px; top: 664px; width: 96px; height: 40px; }

@layout title extends title {
  background: url(media/title-background.jpg);
}
```

## The archive

As for a `.deck` file (see [The archive](deck-file.md#the-archive)):

- A ZIP archive, entries stored or compressed with Deflate, no
  encryption, UTF-8 names with `/`, case-sensitive, no two names that
  differ only in case.
- The first entry is `mimetype`, stored, holding
  `application/vnd.deck4win.theme+zip` without a line end. Readers accept
  an archive without it.
- `theme.md` and `theme.css` are at the root. A reader also accepts an
  archive whose only root entry is a folder holding them.
- The media type is `application/vnd.deck4win.theme+zip` (not
  registered), the extension `.decktheme`.

## theme.md

`theme.md` says what the theme is. Its **front matter**:

| Key        | Required | Value                                                                                    |
| ---------- | -------- | ---------------------------------------------------------------------------------------- |
| `name`     | yes      | the name decks use (`theme: brand`): lowercase `a`-`z`, `0`-`9`, `-` and `_`              |
| `title`    | no       | the name people see in the Theme menu; without it, `name`                                 |
| `version`  | yes      | `major.minor.patch`, such as `1.2.0`; see [Versions](#versions)                           |
| `author`   | no       | who made it                                                                              |
| `license`  | no       | an SPDX expression, such as `CC-BY-4.0` or `MIT`; fonts have their own licences, see [Media](#media) |
| `requires` | no       | the oldest deck4win version the theme works with, such as `0.2.0`                         |

Other keys are kept and ignored.

The **body** is a description in Markdown, for people: what the theme is
for, and the layouts it adds. The app shows it next to the thumbnail when
choosing a theme. It may be empty.

The file name of a `.decktheme` does not have to match `name`; `name` is
what counts. Writers name the file after it: `brand.decktheme`.

## theme.css and the other CSS files

- `theme.css` is where the theme starts. It is a theme as
  [Themes](themes.md) describes, with every feature of the dialect.
- It may be divided over more CSS files in the package, joined with
  `@import "layouts.css";`. A file is read once, also when it is imported
  more than once.
- `@import` with a **name** (no `.css`, no `/`) builds on another theme:
  a built-in one (`@import "default";`) or an installed one. A theme that
  imports an installed theme depends on it: a deck that uses it does not
  look right without the other one, so writers that embed the theme in a
  deck embed the other one too (see [Themes in a deck](#themes-in-a-deck)).
- `@import` with a **path**, and every `url(...)`, is relative to the CSS
  file it is in, and must stay inside the package. `../` out of the
  package is an error in a `.decktheme` and in a theme in a deck; in a
  folder on disk it works, with a warning.
- `data:` URLs are allowed in `url(...)`, for small pictures.

## Media

Media are the other files of the package: what the CSS refers to.

| Kind     | Formats                              | Used by                                                           |
| -------- | ------------------------------------ | ----------------------------------------------------------------- |
| pictures | PNG, JPEG, GIF, SVG                  | `content: url(...)`, `background: url(...)`, `list-style-image`   |
| fonts    | TrueType: `.ttf`, `.ttc`             | `@font-face`                                                      |
| CSS      | `.css`                               | `@import`                                                         |

- By convention pictures go in `media/` and fonts in `fonts/`; any path in
  the package works.
- Fonts must be TrueType (see [`@font-face`](themes.md#font-face)): OpenType
  fonts with PostScript outlines cannot be embedded in PDFs. A font's
  licence must allow embedding in documents, because every exported PDF
  embeds the characters it uses. A font's licence file may be in the
  package, next to it (`fonts/OFL.txt`).
- Files nothing refers to are allowed (licences, the source of a logo) and
  kept; the app warns about them when checking a theme.
- Slides cannot refer to the media of a theme. A logo that a slide shows
  as content belongs in the deck; a logo that every slide shows because of
  the theme belongs in the theme.

## The thumbnail and the sample

- `thumbnail.png` at the root is the theme's title slide as a PNG, 512
  pixels wide, for the Theme menu and the file picker. Writers make it
  from `sample.md` (or, without it, from a deck with a title slide of the
  theme's own title) on every save.
- `sample.md` is optional: a single-file deck that shows the theme, with a
  slide for each of its layouts. Its front matter has no `theme:`; it is
  always shown with the theme it is in. Theme, Preview theme opens it.

## Where themes live

A deck names its theme with `theme: name`. deck4win looks for it, in this
order:

1. **in the deck**, for a `.deck` file: `themes/<name>/`, a package in the
   folder form (a deck carries no simple form);
2. **next to the deck**: `<name>.decktheme`, the folder `<name>/` with a
   `theme.md`, `<name>.css`, and the same in the `themes` folder next to
   the deck;
3. **installed**, in `%APPDATA%\deck4win\themes`: `<name>.decktheme`, a
   folder `<name>\` with a `theme.md`, or `<name>.css`;
4. **built in**: `default`, `dark` and `paper`, which are packages in the
   app.

A package is found by its file or folder name, and then checked: its
`name` must be the name looked up, or it is skipped with a warning. A
value with `.css`, `.decktheme`, `/` or `\` in it is a path, relative to the
deck, as before.

**Installing** a theme is copying its `.decktheme` into the themes folder:
Theme, Install theme does that, or double-clicking a `.decktheme` file.
An installed theme with a newer version replaces the older one.

## Themes in a deck

A `.deck` file carries its theme, so it looks the same everywhere:

- The theme of a deck is in `themes/<name>/`, in the folder form:
  `themes/brand/theme.md`, `themes/brand/theme.css`,
  `themes/brand/media/logo.svg`. The deck's `index.md` says
  `theme: brand`.
- When the app saves a `.deck` whose theme is not built in, it copies the
  theme into the deck, with the themes it imports by name (other than the
  built-in ones), each into a folder of its own name.
- The copy in the deck wins over an installed theme of the same name
  (it comes first in [the order](#where-themes-live)), so a deck keeps its
  look when the installed theme changes. When the installed theme has a
  newer version, the app offers to update the copy in the deck.
- Theme, Customize theme on a `.deck` edits the copy in the deck. Theme,
  Save theme as makes a `.decktheme` of it.
- The built-in themes are never copied into a deck: they come with every
  copy of deck4win.

## Versions

- `version` is `major.minor.patch`. Raise the patch for changes that do
  not move anything on a slide, the minor version for changes to the look
  (colours, fonts, sizes), and the major version for changes that break
  decks: a layout removed or renamed, regions that show less.
- The app compares versions as numbers (`1.10.0` is newer than `1.9.0`).
- `requires` is checked when a theme is installed or a deck that holds it
  is opened: a theme that needs a newer deck4win is used anyway, with a
  warning that some of it may not work.

## Safety

As for a `.deck` file (see [Safety](deck-file.md#safety)): reject entry
names that are absolute or contain `..`, a drive letter or `\`; limit the
unpacked size; run nothing. A theme is CSS in deck4win's own dialect, read
by deck4win's own parser; it cannot run scripts or reach the network
(`url(https://...)` is not loaded). Fonts are parsed by deck4win's font
reader before they are used, and a font it cannot read is skipped with a
warning.

## The model in Go

Package [`internal/deckfile`](../internal/deckfile) has the package as Go
types, next to those of the deck:

| Type        | Is                                                                                   |
| ----------- | ------------------------------------------------------------------------------------ |
| `Theme`     | a theme package: `ThemeMeta`, its files by path (CSS, pictures, fonts, other), the thumbnail and the sample |
| `ThemeMeta` | the front matter and the description of `theme.md`                                    |
| `ThemeRef`  | how a deck names its theme: a name, found in the deck, installed or built in          |
| `Media`     | any file of the theme, as in a deck                                                   |

A `Deck` holds the themes it carries in `Themes`, by name; their files are
in `themes/<name>/` in the archive. `Theme.Validate` checks the theme on its
own: its name and version, that `theme.css` is there, that every
`@import` path and `url(...)` points to a file in the package of the right
kind, and that fonts are TrueType. `Deck.Validate` checks the themes it
carries as well, and that its `theme:` names one of them or a theme outside
the deck.
