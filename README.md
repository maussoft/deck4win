# deck4win

Slide decks for Windows, written in Markdown and laid out by themes.

A deck is a plain Markdown file. It holds the content and nothing else: no
colours, no positions, no font sizes, no classes, no inline HTML. Everything
about the look lives in a theme, a small CSS file. Change the theme and every
slide follows; give the same deck to someone with another theme and it looks
like theirs.

The window shows the Markdown on the left and the slide the caret is on at the
right, with its speaker notes below. F5 presents the deck full screen, on the
second screen when there is one. File, Export makes a PDF, a PNG per slide, or one HTML file that
plays the deck in a browser, with a speaker view.

![deck4win](screenshot1.png)

deck4win has its own Markdown-to-slide engine. It does not use Marp, Marpit,
Hugo or a browser: text is measured with the fonts' own metrics, so the preview,
the presentation and the PDF break their lines in the same places.

## Documentation

- [Writing decks](docs/decks.md): the deck format, from front matter to
  pictures, and how layouts are chosen.
- [Themes](docs/themes.md): the theme language, in detail, with a complete
  example theme.
- [Coming from Marp](docs/coming-from-marp.md): how deck4win differs from
  Marpit, and how to move decks and themes over.
- [The .deck file](docs/deck-file.md) (draft): a deck as a ZIP of one
  Markdown file per slide, an `index.md` listing them, and its pictures and
  theme.
- [The .decktheme file](docs/theme-file.md) (draft): a theme as a ZIP of its
  CSS, pictures and fonts, with a `theme.md` that names and versions it.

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
transition: fade
notes: Mention the team that did the installer.
---

## What went well

* Shipped the new installer
* Support tickets down by a third

---

## Before and after

The old flow took six steps.

***

The new one takes two.

---

## The view from here

![A landscape](landscape.jpg)
```

- The front matter between the first two `---` lines is the document meta,
  and optional. `title`, `author`, `date`, `footer`, `theme` and `transition`
  are the usual keys; any other key can be used by a theme (see templates
  below).
- A line with only `---` starts a new slide (not inside a code block).
- A slide can start with a front matter of its own, the slide meta, ended by
  another `---`: `layout` picks a layout of the theme and `style` a variant of
  that layout (`layout: image-left`, `style: width-33`), `transition` how the
  slide comes in (`fade`, `push`, `wipe`, `zoom`), `build` how the points of its
  lists come in (`no` for all at once, `appear`, `fade` or `slide`, one by
  one), and `notes` holds the speaker notes (`notes: |`
  for several lines). The layout and its style are the only things a deck can
  say about the look: it names them, it does not describe them.
- `***` or `___` divides a slide into parts, for columns.
- Lists written with `*` bullets (or `1)` numbers) build, as in Marpit.
- HTML comments are speaker notes too, and `<!-- layout: name -->` works, for
  decks from Marpit. Other HTML is ignored.
- Headings, paragraphs, lists (also numbered and task lists), quotes, code,
  tables, links, bold, italic, strikethrough and pictures (PNG, JPEG, GIF, SVG)
  are supported. Picture paths are relative to the deck.

### The layout of a slide

Without a `layout` field the theme picks a layout by the content. The built-in
themes do so in this order:

| Layout              | Chosen when                   |
| ------------------- | ----------------------------- |
| `title-slide`       | the first slide               |
| `section-header`    | the slide has only a heading  |
| `three-content`     | three parts                   |
| `two-content`       | two or more parts             |
| `image`             | only pictures (and a heading) |
| `image-right`       | pictures and text             |
| `quote`             | only a quote (and a heading)  |
| `title-and-content` | anything else                 |

The built-in themes have the layouts of PowerPoint, by the same names, and the
slide types of Marp; see
[Writing decks](docs/decks.md#the-layouts-of-the-built-in-themes). A theme of
your own has its own layouts and choices, see
[Themes](docs/themes.md#which-slides-get-a-layout).

The Layout button in the toolbar shows the layout of the current slide and can
pick another one; it writes or removes the `layout` field for you. Some layouts
have styles, such as `width-33` for a picture that covers a third of the slide
instead of half; Style in the property grid lists them.

## The slide editor

deck4win edits a deck a slide at a time, in the way of PowerPoint:

- **The drawer** on the left shows all slides small; click one to edit it.
  Its context menu (right-click, or the menu key) adds, duplicates, deletes
  and moves slides, picks the layout and presents from the slide. Delete
  removes the slide, Ctrl+Up and Ctrl+Down move it. Drag a slide to move it
  to the line that shows between the slides; hold Ctrl to copy it. Ctrl+click
  and Shift+click select more slides, to drag, duplicate, delete or lay out
  together. Ctrl+Z in the drawer takes a move back.
- **The slide** is shown large, and below it every part has a box of its
  own: the title, a rich text box for each column (with bold, italic,
  strikethrough, code, headings, bullets and numbering from the toolbar),
  and a plain text box for the speaker notes. The layout decides how many
  columns there are for text and for pictures: two for a comparison, none for
  only a title. When a layout has fewer, the content of the others joins the
  last one.
- **Pictures** come from the Insert picture button, the clipboard, or a file
  dropped on the window. In a text column the picture goes in the text at the
  caret, two lines high. Click it to select it: the property grid then has an
  Image section with its height, in lines of text such as `5 lines`, and its
  place in the line: `top`, `middle` or `bottom`. It is not resized by
  dragging. There can be any number of them. The layouts with a place for a
  picture, such as Image right, have a picture column for one: another picture
  there replaces it. It is the first picture of the slide. A picture from
  another folder is copied next to the deck. Right-click a picture column to
  replace or remove the picture, or to make it the background of the slide.
- **The property grid** on the right is a table of names and values, as in the
  Properties window of Visual Basic. Under Image are the height and the place
  of the picture that is selected in the text. Under Slide are the slide's
  layout, its style, columns, transition, build, numbering, header, footer and
  background; under Deck the defaults for every slide. An empty value is the
  default, shown dimmed. Click a value (or press Enter or F2) to change it,
  Delete to empty it. Background has a menu to choose a picture, or to move
  the background to a column. Columns only shows what the layout has.

The deck stays Markdown: every change is written into the file as the
slide's meta and content, so saving and exporting see it at once. Lists
written with `*` show as ordinary bullets in the boxes: when you change the
text, the slide gets `build: yes` instead, so it still builds.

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

A theme is a dialect of CSS. It places **regions**, fixed boxes on the slide,
groups them into **layouts**, and styles the Markdown elements:

```css
@import "default";                     /* build on a built-in theme */

@slide { --accent: #c2410c; font-family: "Segoe UI", sans-serif; }

h2 { color: var(--accent); }
.footer { content: "{footer}"; left: 64px; top: 664px; width: 860px; height: 40px; }

@layout two-content extends title-and-content {
  .body  { display: none; }
  .left  { content: part 1; left: 64px;  top: 176px; width: 556px; height: 476px; }
  .right { content: part 2; left: 660px; top: 176px; width: 556px; height: 476px; }
}
```

[Themes](docs/themes.md) describes all of it: regions and what they can
show, layouts and `extends`, templates, every element and property, fonts,
backgrounds, pictures, and how content is shrunk to fit.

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

### Playing an HTML export

File, Export to HTML (or `deck4win-cli deck.md deck.html`) writes one HTML
file with everything in it: the slides, their fonts (as outlines) and their
pictures. Open it in any browser, no internet needed. The slides look as
they do in the app and the PDF.

The file plays in two windows. The one you open is the display, for the
audience: F makes it full screen. S opens the speaker view, a second window
with the slide, the next slide, the speaker notes, a timer (click it to
start again) and the clock. Move through the deck in either window and the
other one follows, so you can keep the display on the projector and work
from the speaker view. The keys are those of the presentation above, and a
click or a swipe moves on too. The browser may ask to allow pop-ups for the
speaker view.

The speaker notes are in the file, so anyone who gets it can read them. To
hand out a deck without them, pick "Web page without speaker notes" as the
type in the save dialog, or give `deck4win-cli` the `-no-notes` flag.

## Command line

`deck4win-cli` renders a deck without Windows, for scripts and CI:

```sh
go run ./cmd/deck4win-cli deck.md deck.pdf
go run ./cmd/deck4win-cli deck.md deck.html          # one file, plays in a browser
go run ./cmd/deck4win-cli -scale 1.5 deck.md out/     # out/slide-01.png ...
go run ./cmd/deck4win-cli -theme dark -slide 3 deck.md slide3.png
```

## Data

deck4win keeps no log. When you record a problem in bugs4win, deck4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Building

deck4win is written in Go with [Windigo](https://github.com/rodrigocfd/windigo).

```sh
go install github.com/tc-hib/go-winres@latest
./run.sh          # build deck4win.exe and run it under Wine
./run.sh --demo   # the same, with a deck that is made up
./screenshot.sh   # make the picture in this readme, with --demo in Wine
./release.sh      # build the release exe and the MSI installer
go test ./...
```

With `--demo` the settings are the defaults, and nothing is read or saved.

## Licence

MIT, see [LICENSE](LICENSE). Copyright Maussoft B.V.
