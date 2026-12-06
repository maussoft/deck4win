# deck4win

Slide decks for Windows, written in Markdown and laid out by themes.

A deck is a plain Markdown file. It holds the content and nothing else: no
colours, no positions, no font sizes, no classes, no inline HTML. Everything
about the look lives in a theme, a small CSS file. Change the theme and every
slide follows; give the same deck to someone with another theme and it looks
like theirs.

The window shows the Markdown on the left and the slide the caret is on at the
right, with its speaker notes below. F5 presents the deck full screen, on the
second screen when there is one. File, Export makes a PDF or a PNG per slide.

deck4win has its own Markdown-to-slide engine. It does not use Marp, Marpit,
Hugo or a browser: text is measured with the fonts' own metrics, so the preview,
the presentation and the PDF break their lines in the same places.

## A deck

```markdown
---
title: Quarterly review
author: Maussoft B.V.
date: December 2026
footer: Quarterly review
theme: default
---

# Quarterly review

Where we are and where we go

---

## What went well

- Shipped the new installer
- Support tickets down by a third

<!-- Mention the team that did the installer. -->

---

## Before and after

The old flow took six steps.

***

The new one takes two.

---

## The view from here

![A landscape](landscape.jpg)
```

- The front matter between the first two `---` lines is optional. `title`,
  `author`, `date`, `footer` and `theme` are the usual keys; any other key can
  be used by a theme (see templates below).
- A line with only `---` starts a new slide (not inside a code block).
- `***` or `___` divides a slide into parts, for columns.
- `<!-- layout: name -->` picks a layout of the theme for one slide. It is the
  only thing a deck can say about the look, and it names a layout, it does not
  describe one.
- Any other HTML comment is a speaker note. Other HTML is ignored.
- Headings, paragraphs, lists (also numbered and task lists), quotes, code,
  tables, links, bold, italic, strikethrough and pictures (PNG, JPEG, GIF, SVG)
  are supported. Picture paths are relative to the deck.

### The layout of a slide

Without a `layout` comment the layout follows from the content, in this order:

| Layout        | Chosen when                                        |
| ------------- | -------------------------------------------------- |
| `title`       | the first slide                                    |
| `section`     | the slide has only a heading                       |
| `columns-3`   | three parts                                        |
| `columns`     | two parts                                          |
| `image`       | only pictures (and a heading)                      |
| `image-right` | pictures and text                                  |
| `quote`       | only a quote (and a heading)                       |
| `default`     | anything else                                      |

A theme that lacks a layout falls back to `default`. The Layout button in the
toolbar shows the layout of the current slide and can pick another one; it
writes or removes the `layout` comment for you.

## Themes

`theme: name` in the front matter picks a theme. deck4win looks for it, in
this order:

1. a path ending in `.css`, relative to the deck;
2. `name.css` next to the deck;
3. `themes\name.css` next to the deck;
4. `%APPDATA%\deck4win\themes\name.css`;
5. the built-in themes: `default`, `dark` and `paper`.

So a theme next to the deck wins over a built-in theme of the same name. Theme,
Customize theme copies the current built-in theme next to the deck and opens it
in your CSS editor; the preview follows when you save it.

### The theme language

A theme is a subset of CSS, with two additions: regions and layouts.

```css
@import "default";            /* start from another theme */

@font-face { font-family: "Brand"; src: url("brand.ttf"); }

@slide {                      /* the slide and the defaults for its text */
  --accent: #c2410c;          /* custom properties, used with var() */
  width: 1280px;
  height: 720px;
  background: #fff;
  font-family: "Brand", "Segoe UI", sans-serif;
  font-size: 30px;
  color: #222;
}

h1 { font-size: 56px; color: var(--accent); }
li::marker { color: var(--accent); }

/* A region is a box on the slide, named by a class. */
.footer {
  content: "{footer}";
  left: 64px; top: 664px; width: 860px; height: 40px;
  font-size: 18px;
}

@layout default {
  .title { content: title; left: 64px; top: 40px; width: 1152px; height: 112px; vertical-align: bottom; }
  .body  { content: body;  left: 64px; top: 176px; width: 1152px; height: 476px; }
}

@layout columns extends default {
  .body  { display: none; }
  .left  { content: part 1; left: 64px;  top: 176px; width: 556px; height: 476px; }
  .right { content: part 2; left: 660px; top: 176px; width: 556px; height: 476px; }
  .left h3 { color: var(--accent); }   /* an element in one region */
}
```

Regions outside a layout are on every slide; a layout can hide one with
`display: none`. A layout that `extends` another gets its regions and rules
and can change them.

The `content` of a region says what goes in it:

| `content`             | What                                                    |
| --------------------- | ------------------------------------------------------- |
| `title`               | the heading the slide starts with                       |
| `body`                | the rest of the slide                                   |
| `part 1`, `part 2`... | one part of the slide; extra parts go in the last one   |
| `images`              | the pictures, taken out of the body                     |
| `"text {key}"`        | a template with front matter values, `{page}`, `{pages}`; `\A` is a new line. Skipped when all its values are empty |
| `url(file.png)`       | a picture of the theme, such as a logo                  |
| none                  | a shape: only its background                            |

Regions take `left`, `top`, `right`, `bottom`, `width`, `height` (px or % of
the slide), `padding`, `background`, `border-radius`,
`vertical-align` (top, middle, bottom), `text-align`, `gap` and, for pictures,
`object-fit` (contain, cover, fill). Text that does not fit is made smaller
until it does; `fit: none` turns that off. Elements take the usual text
properties: `font-family`, `font-size`, `font-weight`, `font-style`, `color`,
`line-height`, `text-align`, `text-transform`, `text-decoration`,
`letter-spacing`, `background`, `padding`, `margin`, `border-left`,
`border-bottom`, `border-radius` and, for lists, `list-style-type`. Lengths are px, em, rem or %.

`deck4win-cli -print-theme default` prints the default theme, which uses all
of the above.

## Keys

| Key                  | Does                                  |
| -------------------- | ------------------------------------- |
| Ctrl+Enter           | new slide after this one              |
| Ctrl+PgUp, Ctrl+PgDn | previous, next slide                  |
| F5, Shift+F5         | present from the start, from this slide |
| Ctrl+R               | reload the theme and pictures         |
| Ctrl+= and Ctrl+-    | bigger and smaller editor text        |

While presenting: the arrows, Space, PgUp/PgDn and the mouse move between
slides, a number and Enter go to that slide, Home and End to the first and
last, B and W show a black or white screen, Esc ends.

## Command line

`deck4win-cli` renders a deck without Windows, for scripts and CI:

```sh
go run ./cmd/deck4win-cli deck.md deck.pdf
go run ./cmd/deck4win-cli -scale 1.5 deck.md out/     # out/slide-01.png ...
go run ./cmd/deck4win-cli -theme dark -slide 3 deck.md slide3.png
```

## Building

deck4win is written in Go with [Windigo](https://github.com/rodrigocfd/windigo).

```sh
go install github.com/tc-hib/go-winres@latest
./run.sh          # build deck4win.exe and run it under Wine
./release.sh      # build the release exe and the MSI installer
go test ./...
```

## Licence

MIT, see [LICENSE](LICENSE). Copyright Maussoft B.V.
