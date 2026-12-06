# Writing decks

A deck4win deck is one Markdown file (`.md` or `.markdown`, UTF-8). It holds
the content of the slides and nothing about how they look. The look, from
the size of a slide to the colour of a bullet, belongs to the
[theme](themes.md).

This page describes everything a deck can contain. When something here says
"the theme decides", see [Themes](themes.md) for how.

- [The shape of a deck](#the-shape-of-a-deck)
- [Front matter](#front-matter)
- [Slides](#slides)
- [Parts](#parts)
- [Layouts](#layouts)
- [Speaker notes](#speaker-notes)
- [Markdown on a slide](#markdown-on-a-slide)
- [Pictures](#pictures)
- [What a deck cannot do](#what-a-deck-cannot-do)
- [When content does not fit](#when-content-does-not-fit)
- [Warnings](#warnings)
- [A complete example](#a-complete-example)

## The shape of a deck

```markdown
---
title: Quarterly review
author: Maussoft B.V.
date: December 2026
footer: Quarterly review, Q4 2026
theme: default
---

# Quarterly review

Where we are and where we go

---

## What went well

- Shipped the new installer
- Support tickets down by a third

<!-- Thank the installer team. -->

---

## Before and after

The old flow took six steps.

***

The new one takes two.
```

From top to bottom:

1. The **front matter**, between the first two `---` lines: values about the
   deck as a whole.
2. **Slides**, separated by lines of `---`.
3. Within a slide, **parts**, separated by `***` (or `___`), for content that
   belongs side by side.
4. **HTML comments** on their own lines: speaker notes, or the one
   directive a slide can have, `<!-- layout: name -->`.

## Front matter

The front matter is optional. When the very first line of the file is
`---`, everything up to the next `---` line is front matter.

```markdown
---
title: Quarterly review
author: "Maussoft B.V."
date: December 2026
footer: Quarterly review, Q4 2026
theme: dark
event: All hands
---
```

- Each line is `key: value`. Keys are not case-sensitive (`Title` and
  `title` are the same key).
- Values may be wrapped in single or double quotes; the quotes are removed.
  Quotes are only needed to keep spaces at the start or the end.
- Everything after the first `:` is the value, so a value may contain `:`
  (`date: 10:30, Monday`).
- Lines starting with `#` are comments. Empty lines and lines without a `:`
  are skipped.
- It is not full YAML: there are no lists, no nested values and no
  multi-line values.

### Keys with a meaning

| Key      | Used for                                                                                     |
| -------- | -------------------------------------------------------------------------------------------- |
| `theme`  | The theme of the deck, see [Choosing a theme](#choosing-a-theme). Without it: `default`.      |
| `title`  | The title of the PDF and of the presentation window. Themes may show it.                     |
| `author` | The author of the PDF. The built-in themes show it on the title slide.                       |
| `date`   | The built-in themes show it on the title slide.                                              |
| `footer` | The built-in themes show it at the bottom of every slide except the title slide and pictures. |

Any other key is allowed. It does nothing by itself, but a theme can show it
anywhere with a template such as `content: "{event}"` (see
[Templates](themes.md#templates)). That is how a deck passes text to its
theme without saying where or how it is shown.

### Choosing a theme

`theme:` names a theme or a CSS file:

```markdown
theme: dark                 # a theme by name
theme: brand                # brand.css next to the deck, or in themes\
theme: ../shared/brand.css  # a file, relative to the deck
```

A name is looked up in this order, and the first match wins:

1. `<name>.css` in the folder of the deck;
2. `<name>.css` in the `themes` folder next to the deck;
3. `<name>.css` in `%APPDATA%\deck4win\themes`, for themes you use in
   many decks (Theme, Open the themes folder);
4. the built-in themes: `default`, `dark` and `paper`.

A value that ends in `.css` or contains `/` or `\` is a file path, relative
to the deck. A theme that cannot be found is replaced by `default`, with a
warning.

Because the folder of the deck comes first, a `default.css` next to a deck
replaces the built-in default theme for that deck only. This is what Theme,
Customize theme does: it copies the built-in theme next to the deck, so you
can change it without changing any other deck.

## Slides

A line that is exactly `---` starts a new slide. Spaces after the dashes are
allowed; spaces before them are not.

```markdown
# First slide

---

## Second slide
```

- Blank lines around `---` are not needed (but make the file easier to
  read).
- A `---` inside a fenced code block (` ``` ` or `~~~`) is part of the code,
  not a slide break.
- A `---` at the end of the file does not make an empty last slide.
- An empty slide in the middle (two `---` lines with nothing but blank
  lines between) is kept, as a slide with only its theme's decoration.

> **Setext headings do not exist in a deck.** In plain Markdown,
> `Title` followed by a line of `---` is a level 2 heading. In a deck that
> `---` is a slide break, so `Title` ends up as a paragraph at the end of the
> previous slide. Write headings with `#`.

> **`---` with spaces in front is not a slide break.** `   ---` (indented
> one to three spaces) is a Markdown thematic break, which divides the slide
> into [parts](#parts).

### The first slide

The first slide is the title slide: the theme gives it the `title` layout
(unless it names another one). A title slide typically holds a `#` heading
and a subtitle; the theme adds the author and the date from the front
matter.

```markdown
# Quarterly review

Where we are and where we go
```

## Parts

A thematic break, `***` or `___` on a line of its own, divides a slide into
parts. Parts are content that belongs side by side: two options, before and
after, three steps.

```markdown
## Two options

Keep the old installer.

- Known to work
- No new risks

***

Ship the new one.

- Per user, no admin rights
- Half the size
```

- With two parts the slide gets the `columns` layout, with three parts
  `columns-3`, unless it [names a layout](#naming-a-layout).
- The heading at the top of the slide is not in a part: it is the title of
  the whole slide.
- A layout shows as many parts as it has part regions. Parts beyond that
  join the last one: four parts in `columns` show as part 1 on the left and
  parts 2, 3 and 4 below each other on the right.
- In a layout without part regions (such as `default`), the parts are shown
  below each other, as one body.
- `---` cannot be used for parts, it is the slide break. `- - -` and
  `* * *` (with spaces) are thematic breaks too, and so are parts.

## Layouts

Every slide gets one of the theme's layouts. A layout is a set of regions
(boxes) on the slide, and decides which content goes in which region. The
deck never says where things go; it only says what they are.

### The automatic choice

Without a directive, deck4win picks a layout from the content of the slide.
The rules are tried in this order, and the first one that matches wins:

| Order | The slide                                                          | Layout        |
| ----- | ------------------------------------------------------------------ | ------------- |
| 1     | is the first slide                                                 | `title`       |
| 2     | has only a heading (of any level)                                  | `section`     |
| 3     | has three parts                                                    | `columns-3`   |
| 4     | has two or more parts                                              | `columns`     |
| 5     | has pictures, and besides a heading nothing else                   | `image`       |
| 6     | has pictures and other content                                     | `image-right` |
| 7     | has one quote, and besides a heading nothing else                  | `quote`       |
| 8     | anything else                                                      | `default`     |

"Pictures" are [pictures on a paragraph of their own](#pictures), at the
top level of the slide. Speaker notes do not count as content.

When the theme does not have the chosen layout, `default` is used (a theme
without `columns-3` falls back to `columns` for three parts first). Every
theme should have a `default` layout; the built-in themes have all of the
above, plus `image-left` and `blank`.

### Naming a layout

A slide can name its layout with one comment:

```markdown
## Our office

<!-- layout: image-left -->

![The office](office.jpg)

Five minutes from the station.
```

- The comment must be on its own lines (an HTML block), anywhere on the
  slide. The usual place is right after the heading or at the top.
- `layout` and the name are not case-sensitive. Names consist of letters,
  digits, `-` and `_`.
- When there are several, the last one wins.
- A name the theme does not have gives the `default` layout and a warning.
- The directive is the only thing a deck can say about the look of a
  slide. It names a layout of the theme; it cannot describe one. Change
  the theme, and the slide gets the new theme's layout of that name.

In the app, the Layout button in the toolbar (and Slide, Layout) shows the
layout of the current slide and lists the theme's layouts. Picking one
writes the directive; picking Automatic removes it.

### The layouts of the built-in themes

| Layout        | What it shows                                                                    |
| ------------- | -------------------------------------------------------------------------------- |
| `title`       | The title of the deck: heading, subtitle, author and date, on the accent colour. |
| `section`     | The start of a section: a large centered heading, with optional text below it.   |
| `default`     | A heading and the content below it.                                              |
| `columns`     | A heading and two parts side by side.                                            |
| `columns-3`   | A heading and three parts side by side.                                          |
| `image-right` | A heading, text on the left and the pictures on the right.                       |
| `image-left`  | A heading, the pictures on the left and text on the right.                       |
| `image`       | The pictures filling the slide, with the heading on a dark band at the bottom.   |
| `quote`       | A quote, large and centered.                                                     |
| `blank`       | All content in one large region, without a separate title.                       |

All but `title` and `image` show the footer and the slide number.

## Speaker notes

Every HTML comment on its own lines, other than a layout directive, is a
speaker note.

```markdown
## Revenue

![Revenue per quarter](revenue.svg)

<!--
Q3 was lower because of the summer.
Mention the new contract with the city.
-->

<!-- Ask for questions. -->
```

- Notes are shown below the preview in the app (View, Speaker notes) and in
  the speaker view of an HTML export. They are never on the slide, in the
  presentation or in the PDF. An HTML export contains them, unless it is
  made without speaker notes (a file type in the save dialog, or
  `deck4win-cli -no-notes`).
- A slide can have several notes; they are shown in order, with a blank
  line between them.
- A note can span several lines.
- A comment inside a paragraph (`Some text <!-- like this --> here`) is
  not a note: it is left out entirely.
- A comment inside a list item is a note of the slide.

## Markdown on a slide

deck4win reads [CommonMark](https://commonmark.org/) with the GitHub
extensions for tables, strikethrough, task lists and bare links. What each
element looks like is up to the theme; the element names in the right
column are the ones a theme styles (see [Elements](themes.md#elements)).

### Block elements

| Markdown                                 | Is                                | Theme element  |
| ---------------------------------------- | --------------------------------- | -------------- |
| `# Heading` to `###### Heading`          | a heading of level 1 to 6         | `h1` to `h6`   |
| text with a blank line after it          | a paragraph                       | `p`            |
| `- item`, `* item`, `+ item`             | a bullet list                     | `ul`, `li`     |
| `1. item`, `1) item`                     | a numbered list                   | `ol`, `li`     |
| `- [ ] open`, `- [x] done`               | a task list                       | `ul`, `li`     |
| `> quoted`                               | a quote                           | `blockquote`   |
| ` ``` ` or `~~~` fences, or 4 spaces in  | a code block                      | `pre`          |
| GitHub table                             | a table                           | `table`, `th`, `td` |
| `![alt](file.png)` alone on a line       | a picture                         | `img` (or the `images` region) |
| `***`, `___`                             | a part break                      | (none)         |

#### Headings

The heading the slide starts with is its **title**. Layouts with a title
region put it there, apart from the rest. Any level can be the title; the
built-in themes use `#` for the title slide and sections and `##` for other
slides, but nothing requires that. The level only selects the style (`h1`
or `h2` rules).

A heading that is not the first block of the slide stays in the body, as a
heading within the content.

#### Paragraphs and line breaks

Lines of text are joined into a paragraph; a line break in the file is a
space. For a hard line break within a paragraph, end the line with two
spaces or a backslash:

```markdown
Maussoft B.V.\
Utrecht
```

Text is wrapped at spaces. A word that is wider than its region is broken
between letters.

#### Lists

```markdown
- First point
- Second point
  - A nested point
    - Nested deeper
- Third point

3. Numbered from three
4. Next

- [x] Done
- [ ] Still open
```

- Bullets change with the nesting level: `•`, `–`, `◦`, then again from
  `•`. A theme can choose another bullet with `list-style-type`.
- Numbered lists keep the number of their first item, and are numbered
  `1.`, `2.`, ... (with `)` in the Markdown too).
- Task lists show `☐` and `☑` instead of the bullet.
- A list without blank lines between its items is *tight*: its items have
  no space between them other than the theme's `li` margin. With blank lines
  between the items, each item is a paragraph, with the paragraph spacing of
  the theme.
- An item can hold several paragraphs, nested lists, code and quotes, by
  indenting them to the text of the item.

#### Quotes

```markdown
> Simplicity is prerequisite for reliability.
>
> Edsger W. Dijkstra
```

A slide with only a quote (and perhaps a heading) gets the `quote` layout.
A quote can hold any other blocks, including lists and code.

#### Code

````markdown
```go
func main() {
    fmt.Println("hello, slides")
}
```
````

- Code keeps its lines as they are: it is never wrapped. When a line is
  wider than the region, the whole block is set in a smaller font (down to
  half its size) so it fits.
- Tabs are four spaces.
- The language after the fence is allowed but not used: there is no
  syntax highlighting.

#### Tables

```markdown
| Layout    | Chosen when      |   Regions |
| --------- | :--------------: | --------: |
| title     | the first slide  |         3 |
| columns   | two parts        |         3 |
```

- The colons in the second line set the alignment of a column: `:---`
  left, `:---:` centered, `---:` right.
- The header row is bold unless the theme says otherwise.
- A table is as wide as its content needs; when that is wider than the
  region, columns are narrowed and their text is wrapped.
- Rows of different lengths are allowed: missing cells are empty.

### Inline elements

| Markdown                         | Is                    | Theme element |
| -------------------------------- | --------------------- | ------------- |
| `**bold**`, `__bold__`           | strong emphasis       | `strong`      |
| `*italic*`, `_italic_`           | emphasis              | `em`          |
| `***both***`                     | both                  | `strong`, `em`|
| `~~struck~~`                     | strikethrough         | `del`         |
| `` `code` ``                     | inline code           | `code`        |
| `[text](https://example.com)`    | a link                | `a`           |
| `<https://example.com>`          | a link                | `a`           |
| `https://example.com`            | a link (bare URLs)    | `a`           |
| `<info@example.com>`             | a mail link           | `a`           |
| `\*`                             | a literal `*`         |               |

Links are clickable in the PDF and in an HTML export. In the app they are
only styled.

Characters a font lacks (such as symbols or emoji) are taken from another
installed font that has them.

## Pictures

A picture is a picture of the slide when it stands **on a paragraph of its
own**:

```markdown
## The view from here

![A landscape](landscape.jpg)
```

Several pictures on one line, on consecutive lines or in consecutive
paragraphs form one row, side by side:

```markdown
![Before](before.png) ![After](after.png)
```

- **Formats:** PNG, JPEG, GIF (the first frame) and SVG.
- **Paths** are relative to the deck: `pictures/chart.svg`,
  `../shared/logo.png`. Absolute paths and `file://` URLs work too; spaces
  may be written as `%20`. `data:` URLs are supported.
- **Pictures on the web** (`https://...`) are not downloaded: save them
  next to the deck. A picture that cannot be read is shown as a grey box
  with its alt text, and a warning.
- **The alt text** (between the brackets) is shown in that grey box, so it
  is worth writing.
- **Size:** a picture is never larger than its region allows; the deck
  cannot set a size. In layouts with an `images` region (`image`,
  `image-right`, `image-left`) the pictures are taken out of the text and
  fill that region. In other layouts they stay in the flow of the text and
  share the height that the text leaves free.
- **A picture inside text** (`see ![this](x.png) here`) is not a picture of
  the slide: only its alt text is shown.
- Changes to a picture file show in the app when you switch back to it.

## What a deck cannot do

The strict line between content and look is the point of deck4win, so a
deck has no way to:

- set a colour, a font, a size or a position;
- add a class or a style to a slide or an element;
- give a slide a background picture (a theme layout can: see
  [Backgrounds](themes.md#backgrounds));
- size a picture;
- use HTML: HTML blocks and inline HTML are left out (comments are notes);
- build up a slide step by step, or animate.

What a deck can do instead: choose the theme (`theme:`), pass values to it
(front matter), name a layout for one slide (`<!-- layout: name -->`), and
structure its content with headings, parts, lists and pictures. When a slide
needs a look that no layout gives, add a layout to the theme, with a name
that says what the slide *is* (`big-number`, `team`, `agenda`), and name it
on the slide.

Not supported in the Markdown: footnotes, definition lists, math, emoji
short codes (`:smile:`; type the emoji itself), diagrams in code blocks,
and setext headings (see [Slides](#slides)).

## When content does not fit

Every region of a layout has a fixed size. When the content of a slide is
larger than its region, deck4win sets it smaller, all of it evenly (text,
spacing and pictures), until it fits. It goes down to 30% of the theme's
sizes. A slide that still does not fit gets a warning, and its content runs
past the bottom of the region.

When a slide shrinks a lot, it usually has too much on it: split it in two.

## Warnings

Problems are shown in the status bar of the app, and printed by
`deck4win-cli`. A deck renders anyway; the warnings say what went wrong:

| Warning                                         | Means                                                                       |
| ----------------------------------------------- | --------------------------------------------------------------------------- |
| `theme "x" not found, using the default theme`  | No theme of that name, see [Choosing a theme](#choosing-a-theme).          |
| `slide N: the theme has no layout "x"`          | The layout directive names a layout the theme does not have.               |
| `slide N: the content does not fit in region .x`| Even at 30% the content is too large; split the slide.                      |
| `slide N: layout x has no region for the body`  | The named layout has nowhere to show the content (a theme problem).        |
| `slide N: more parts than layout x has columns` | Extra parts were joined into the last column.                              |
| `picture x: ...`                                | A picture could not be read, or is on the web.                             |
| `theme.css:12: ...`                             | A problem in the theme, with its file and line; see [Themes](themes.md).    |

## A complete example

[`examples/demo.md`](../examples/demo.md) uses every layout of the built-in
themes. Open it in deck4win, or render it:

```sh
deck4win-cli examples/demo.md demo.pdf
deck4win-cli examples/demo.md demo.html
deck4win-cli -theme paper examples/demo.md demo-paper.pdf
```
