# The .deck file

Status: draft, version 1. Not implemented yet.

A `.deck` file is a deck in one file, made of many: a ZIP archive with an
`index.md` that lists the slides in order, one Markdown file per slide, and
the pictures, themes and fonts the slides use. It is to a deck what a
`.docx` is to a document: one file to send, open and save, with plain text
inside that any tool can read.

The same files in a folder, not zipped, are a deck too: the **folder
form**. It is the form for version control, where a change to one slide is
a change to one file. A `.deck` file is that folder, zipped.

This page specifies both. Everything about the Markdown itself, the meta
fields and the layouts is as in [Writing decks](decks.md); this page only
says how a deck is divided over files.

- [Why](#why)
- [An example](#an-example)
- [The archive](#the-archive)
- [index.md](#indexmd)
- [Slide files](#slide-files)
- [The thumbnail](#the-thumbnail)
- [Pictures and other files](#pictures-and-other-files)
- [Themes](#themes)
- [Reading](#reading)
- [Writing](#writing)
- [Converting from and to one Markdown file](#converting-from-and-to-one-markdown-file)
- [Safety](#safety)
- [The model in Go](#the-model-in-go)
- [Later](#later)

## Why

A deck in one Markdown file works well for text, less well for the rest:

- **Pictures live outside it.** A deck with pictures is a Markdown file and
  a folder; send only the file and the pictures are gone. A `.deck` file
  holds them.
- **Themes live outside it.** A deck that uses its own theme looks
  different on a computer without that theme. A `.deck` file can hold its
  theme and its fonts.
- **One slide is one unit.** The slide editor, the drawer and version
  control all think in slides. With a file per slide, reordering slides is
  reordering a list, and a change to a slide is a change to its file.
- **Slide separators go away.** In one file, `---` divides slides and
  opens front matter, which makes the format subtle (see
  [Slide meta](decks.md#slide-meta)). In a slide file, the front matter is
  simply the front matter of the file.

## An example

```text
review.deck
├── mimetype
├── index.md
├── thumbnail.png
├── slides/
│   ├── title.md
│   ├── went-well.md
│   ├── options.md
│   └── view.md
├── media/
│   ├── chart.svg
│   └── landscape.jpg
└── themes/
    └── brand/
        ├── theme.md
        ├── theme.css
        ├── media/
        │   └── logo.svg
        └── fonts/
            └── Inter.ttf
```

`index.md`:

```markdown
---
title: Quarterly review
author: Maussoft B.V.
date: December 2026
footer: Quarterly review, Q4 2026
theme: brand
transition: fade
---

# Quarterly review

1. [Quarterly review](slides/title.md)

## Results

2. [What went well](slides/went-well.md)
3. [Two options](slides/options.md)

## Outlook

4. [The view from here](slides/view.md)
```

`slides/options.md`:

```markdown
---
layout: two-content
build: yes
notes: |
  Start with the left column.
---

## Two options

Keep the old installer.

- Known to work

***

Ship the new one.

![The new installer](../media/chart.svg)
```

## The archive

- A `.deck` file is a ZIP archive (PKZIP, as `.docx`, `.odp` and `.epub`
  are), with entries stored or compressed with Deflate. ZIP64 is allowed.
  Encryption is not.
- The first entry is `mimetype`, stored (not compressed), without extra
  fields, holding the ASCII text `application/vnd.deck4win.deck+zip` and
  no line end. Readers use it to recognise the file without unpacking it,
  as EPUB and OpenDocument do. A reader must still accept an archive
  without it.
- `index.md` is at the root of the archive. A reader also accepts an
  archive whose only root entry is a folder with `index.md` in it (what
  zipping a folder from Explorer gives), and reads that folder as the root.
- Entry names are UTF-8 (the ZIP language encoding flag is set), use `/`
  between folders and are case-sensitive. Readers on Windows must report
  two names that differ only in case as an error, not overwrite one with
  the other.
- Text files are UTF-8, without a byte order mark (readers ignore one),
  with `\n` line ends (readers accept `\r\n`).
- The media type is `application/vnd.deck4win.deck+zip`, the extension
  `.deck`. The media type is not registered.

The folder form is the same tree as plain files, with `index.md` in the
folder; `mimetype` may be left out of it.

## index.md

`index.md` is the deck: its document meta and the order of its slides.

**The front matter** is the document meta, exactly as the front matter
of a single-file deck: `title`, `author`, `date`, `theme`, `transition`,
`build`, `numbering`, `background`, `header`, `footer`, `lang` and any key
a theme uses. `split` has no meaning here (see
[Converting](#converting-from-and-to-one-markdown-file)).

**The slides** are the links in the body that point to a `.md` file, in the
order they appear, wherever they are:

- The usual form is a numbered list with one link per item:
  `1. [What went well](slides/went-well.md)`. Bullet lists and links in
  paragraphs count too.
- The **link text** is for people: it says what the slide is. The slide
  file is what counts; a link text that no longer matches the slide's
  title is not an error. Writers write the slide's title (or its file name
  when it has none).
- The **link target** is a path relative to `index.md`, with `%20` for a
  space. Fragments (`#...`) and links to anything but a `.md` file in the
  deck (web pages, pictures) are not slides: they are left alone.
- Every slide file is linked exactly once: one file is one slide. A
  slide that should appear twice is two files (Duplicate slide makes the
  copy). A `.md` file that `index.md` does not link to is not a slide; it
  is carried along as media.
- Slides are not shared between decks: links point into the deck only.
- Item numbers are not read: the order of the links is the order of the
  slides. Writers number the items 1, 2, 3, ... across the whole file, so
  the index reads as a table of contents.

**Headings** in the body divide the deck into **sections**: the slides
after a heading belong to it, until the next heading of the same or a
higher level. Sections do not change the slides; the app shows them as
groups in the drawer (like the sections of PowerPoint) and can collapse,
move and present them. A `#` heading at the top that repeats the title of
the deck is not a section.

**Anything else** in the body (paragraphs, comments) is kept by writers
and ignored by readers: a place for notes about the deck as a whole.

## Slide files

A slide file is one slide, written exactly as one slide of a single-file
deck, but with a front matter of its own instead of one between `---`
lines:

- An optional **front matter**, between `---` on the first line and the
  next `---` line, with the slide meta: `layout`, `style`, `transition`,
  `build`, `notes`, `numbering`, `background`, `header`, `footer`. Unlike in a
  single-file deck, any key is allowed here: there is no slide content to
  mistake it for. Keys a theme uses as `{name}` in a template work per
  slide.
- The **content** after it: the title heading, then the parts, divided by
  `***` or `___`.
- A line of `---` after the front matter is a thematic break, so a part
  break, like `***`. Writers write `***`, so the file reads the same in
  deck4win and in a Markdown viewer (where `---` under a line of text makes
  a heading).
- Pictures and links are relative to the **slide file**, not to
  `index.md`: `![Chart](../media/chart.svg)` from `slides/`.
- **Speaker notes** are the `notes` field of the front matter, in the same
  file as the other meta; use `notes: |` for more than one line. HTML
  comments are notes as well, as in a single-file deck.

File names are free; writers make them from the title
(`went-well.md`), lowercase, with `-` for spaces, and add `-2`, `-3`,
... when a name is taken. A slide keeps its file name when its title
changes, so a renamed slide is not a new file to version control. Writers
put slides in `slides/`; readers find them wherever the links point,
inside the deck.

## The thumbnail

`thumbnail.png` at the root is the first slide as a PNG, 512 pixels wide,
for Explorer, file pickers and the recent decks. Writers make it on every
save; it is not part of the deck's content, and a reader shows the deck
the same without it. A reader that finds no thumbnail, or one that is not
a PNG, ignores it.

## Pictures and other files

- Pictures go in `media/` by convention, at any depth; slide files refer
  to them with relative paths. Formats as in [Pictures](decks.md#pictures):
  PNG, JPEG, GIF, SVG.
- Pictures on the web are not part of the deck and are not shown (as in a
  single-file deck).
- A path that leaves the deck (`../../photo.jpg` from `slides/`, or an
  absolute path) is not followed in a `.deck` file. In the folder form it
  is followed, with a warning, because the deck is then not complete.
- Files nothing refers to are kept by writers, so a deck can carry
  material (a source spreadsheet for a chart, say). The app may offer to
  remove them.

## Themes

A deck carries its theme as a theme package in the folder form, as
[The .decktheme file](theme-file.md) specifies:

- `theme:` in `index.md` is a theme **name**, never a path. It is looked up
  in the deck first, in `themes/<name>/`, then installed, then built in
  (see [Where themes live](theme-file.md#where-themes-live)).
- Each theme the deck carries is in a folder of its own name,
  `themes/<name>/`, with its `theme.md`, `theme.css` and its own media
  (pictures, fonts, more CSS). The name in its `theme.md` is the folder
  name.
- A theme that imports another theme by name (other than a built-in one)
  needs that one in the deck too, in its own folder.
- CSS files and fonts belong to a theme, never to the deck's `media/`.
  Slides cannot refer to the media of a theme, and themes cannot refer to
  the media of the deck.
- Writers never put the built-in themes into a deck.

## Reading

1. Open the archive (or the folder), find `index.md`, read its front
   matter.
2. Collect the slide links of the body, in order, with the heading each is
   under.
3. Read each linked slide file as one slide: its front matter is the slide
   meta, its body the content.
4. A link to a file that does not exist gives an empty slide with a
   warning (`slide 4: slides/view.md not found`), so the order of the
   other slides stays as it is.
5. An `index.md` without slide links is a deck without slides.

A reader must not need any file but `index.md` and the files it links to,
directly or through slides and themes.

## Writing

- The app writes the whole archive at once: to a temporary file next to
  the deck, then renamed over it, so a crash never leaves half a deck.
- It writes `mimetype` first, then `index.md`, then `thumbnail.png`, then
  the slides in their order, then the rest. Within that, the order of the entries is stable,
  so saving twice gives the same bytes when nothing changed.
- Entries are compressed with Deflate, except `mimetype` and pictures
  that are compressed already (JPEG, PNG, GIF), which are stored.
- Files the app did not change, including files it does not know, are
  written back as they were.
- Timestamps in the archive are the time of the change of each file, so
  unchanged slides keep theirs.

What the editor does to the files:

| In the app                        | In the deck                                                        |
| --------------------------------- | ------------------------------------------------------------------ |
| edit a slide                      | rewrite its slide file                                             |
| new slide                         | a new slide file, and a link after the current one in `index.md`   |
| move a slide (drag in the drawer) | move its link in `index.md`                                        |
| duplicate a slide                 | a copy of its file, with a new name, and a link to it              |
| delete a slide                    | remove its link and its file                                       |
| new section                       | a heading in `index.md`                                            |
| insert a picture                  | the picture into `media/`, named after its content when it has no name |

## Converting from and to one Markdown file

The two forms hold the same deck, so the app converts both ways (File,
Save as, choosing `.md` or `.deck`):

**From one `.md` file to a `.deck`:**

- The document meta goes to the front matter of `index.md`, except
  `split`, which has done its work: slides that started at a heading become
  slide files like the others.
- Each slide becomes a slide file, with its slide meta as front matter.
- `<!-- layout: x -->` comments become `layout: x`, and comment notes
  become `notes`, so the slide files use only front matter.
- Pictures the slides use are copied into `media/`, and their paths
  rewritten. Pictures on the web stay links.
- A theme that is not built in is copied into `themes/<name>/` as a
  package, with the themes it imports by name; a theme in the simple form
  (one CSS file) gets a `theme.md` with its name and version `0.0.0`.

**From a `.deck` to one `.md` file:**

- The front matter of `index.md` becomes the document meta; each slide's
  front matter becomes its slide meta, between `---` lines; slides follow
  each other in the order of the links.
- A slide front matter key that the single-file format does not allow in
  slide meta is kept, as a theme value, in the document meta when all
  slides agree, and otherwise left out with a warning.
- Sections are left out (a single-file deck has none) with a warning, or
  kept as section slides when the user chooses so.
- Pictures and themes are unpacked into a folder next to the `.md` file,
  named after it, and the paths rewritten.

## Safety

A `.deck` file may come from anyone, so a reader:

- never writes outside a temporary folder of its own when it unpacks, and
  rejects entry names that are absolute, contain `..`, a drive letter or a
  `\`, or are links;
- limits the unpacked size (say 1 GB) and the ratio of unpacked to packed
  size of each entry, against ZIP bombs;
- runs nothing from the deck: no scripts, no HTML (as in any deck, HTML is
  left out), and links are only opened when clicked, in the presentation
  or an export;
- reads only the formats it knows; other files are carried along, never
  opened.

## The model in Go

Package [`internal/deckfile`](../internal/deckfile) is this format as Go
types, strict enough that a deck that passes `Deck.Validate` reads back as
it was written:

| Type        | Is                                                                                      |
| ----------- | --------------------------------------------------------------------------------------- |
| `Deck`      | the whole deck: `DeckMeta`, the `Section`s of the index, the `Slide`s and the `Media` by path, the thumbnail |
| `DeckMeta`  | the front matter of `index.md`; `Defaults` is the slide meta of every slide              |
| `Section`   | a heading of `index.md` and the `SlideRef`s under it                                     |
| `SlideRef`  | a link from the index to a slide file, with its label                                    |
| `Slide`     | a slide file: `SlideMeta`, an optional title `Heading`, and one or more `Part`s           |
| `SlideMeta` | the slide's front matter, notes included; every field has an explicit "inherit" value    |
| `Media`     | any other file: a picture or something else, with its media type; in a theme also CSS and fonts |
| `Theme`     | a theme the deck carries, in `Themes` by name; see [the theme model](theme-file.md#the-model-in-go) |
| `MediaRef`  | a reference from a file to media: the file, and the link as written                      |
| `Path`      | a checked name of a file in the deck; only valid ones can be made                        |

What `Validate` checks, among other things: every name is a valid path and
none differs from another only in case; every slide file is listed once
and every listed file is a slide; every picture and background a slide
refers to is in the deck and is a picture; every theme the deck carries is
valid on its own, in the folder of its name, not built in, with the themes
it imports by name; a part has no part
break in it and, on a slide without a title, does not start with a
heading; transitions, numbering and durations are in range; keys for
themes do not clash with the known ones. `Slide.References` lists what a
slide refers to and `Deck.Unused` the media nothing refers to.

## Later

- **Register the media type** with IANA once the format is stable.
