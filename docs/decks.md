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
- [Slide meta](#slide-meta)
- [Parts](#parts)
- [Layouts](#layouts)
- [Speaker notes](#speaker-notes)
- [Animations](#animations)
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
transition: fade
notes: Thank the installer team.
---

## What went well

* Shipped the new installer
* Support tickets down by a third

---

## Before and after

The old flow took six steps.

***

The new one takes two.
```

From top to bottom:

1. The **front matter**, between the first two `---` lines: the document
   meta, values about the deck as a whole.
2. **Slides**, separated by lines of `---`.
3. At the top of a slide, right after its `---`, an optional **slide meta**:
   a front matter of its own, ended by another `---` line, with the slide's
   layout, transition, build and speaker notes.
4. Within a slide, **parts**, separated by `***` (or `___`), for columns.
   Parts have no meta: the separator is all they need.

Like a stream of YAML documents, every slide is a document that may start
with its own fields: first the document meta, then each slide's meta.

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
- A value of `|` takes the indented lines below it as they are; `>` joins
  them into one line (blank lines still divide paragraphs):

  ```markdown
  notes: |
    First this.
    Then that.
  ```
- It is not full YAML: there are no lists and no nested values.

### Keys with a meaning

| Key      | Used for                                                                                     |
| -------- | -------------------------------------------------------------------------------------------- |
| `theme`  | The theme of the deck, see [Choosing a theme](#choosing-a-theme). Without it: `default`.      |
| `title`  | The title of the PDF and of the presentation window. Themes may show it.                     |
| `author` | The author of the PDF. The built-in themes show it on the title slide.                       |
| `date`   | The built-in themes show it on the title slide.                                              |
| `footer` | The built-in themes show it at the bottom of every slide except the title slide and pictures. |
| `transition` | The transition of every slide, see [Animations](#animations). Without it: the theme's.  |
| `build`  | how the points of every list of the deck come in: `no`, `appear`, `fade` or `slide` ([builds](#animations)) |
| `numbering` | `hide` or `skip` for every slide, see [Slide meta](#slide-meta).                            |
| `background` | A picture covering every slide, see [Slide meta](#slide-meta).                             |
| `header` | Text the built-in themes show at the top of every slide but the title slide and pictures.       |
| `split`  | `2` starts a new slide at every `#` and `##` heading too (any level from 1 to 6: that level and above). |
| `lang`   | The language of the deck, for the HTML export (`lang: nl`).                                     |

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

The first slide is the title slide: the theme gives it the `title-slide` layout
(unless it names another one). A title slide typically holds a `#` heading
and a subtitle; the theme adds the author and the date from the front
matter.

```markdown
# Quarterly review

Where we are and where we go
```

## Slide meta

A slide can start with a front matter of its own: lines of `key: value`
right after its `---` (no blank line between), ended by a line of `---`.

```markdown
---
layout: two-content
transition: push
build: yes
notes: |
  Start with the left column.
  Ask who has used the old installer.
---

## Two options

Keep the old installer.

***

Ship the new one.
```

| Key          | Value                                                                      |
| ------------ | -------------------------------------------------------------------------- |
| `layout`     | a layout of the theme, see [Naming a layout](#naming-a-layout)             |
| `style`      | a style of that layout, such as `width-33`, see [Styles of a layout](#styles-of-a-layout) |
| `transition` | how the slide comes in: `none`, `fade`, `push`, `wipe` or `zoom`           |
| `build`      | how the points of its lists come in: `no` (all at once), `appear`, `fade`, `slide` |
| `notes`      | the speaker notes; use `|` for more than one line                          |
| `numbering`  | `hide`: no slide number on this slide; `skip`: not counted either          |
| `background` | a picture covering the slide, behind the content (`background: sky.jpg`)   |
| `header`, `footer` | text for the theme's header and footer, instead of the deck's        |

- The document meta gives every slide its default: `transition`, `build`,
  `numbering`, `background`, `header` and `footer` there apply to all
  slides, and a slide's meta overrides them for that slide only. Nothing
  carries over from one slide to the next.
- These keys are the only ones. A slide that starts with any other
  `key: value` line, such as `Price: 10 euro`, starts with content.
- The first slide's meta comes after the document meta:

  ```markdown
  ---
  title: Quarterly review
  ---
  layout: lead
  ---

  # Quarterly review
  ```

  A deck without document meta starts with an empty one (`---` twice) to
  give its first slide meta.
- The syntax is the one of [Slidev](https://sli.dev/guide/syntax#frontmatter-layouts),
  and of the front matter of the deck: a deck is a series of documents,
  each with its own fields.

### Slides at headings

`split: 2` in the document meta also starts a new slide at every heading
of level 2 or higher (`#` and `##`), as if a `---` stood before it. A
heading that is the first content of a slide does not start another one,
so `---` and a heading can still be used together. Such a slide has no
meta of its own until you add a `---` before its heading.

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

- With two parts the slide gets the `two-content` layout, with three parts
  `three-content`, unless it [names a layout](#naming-a-layout).
- The heading at the top of the slide is not in a part: it is the title of
  the whole slide.
- A layout shows as many parts as it has part regions. Parts beyond that
  join the last one: four parts in `two-content` show as part 1 on the left and
  parts 2, 3 and 4 below each other on the right.
- In a layout without part regions (such as `title-and-content`), the parts are shown
  below each other, as one body.
- `---` cannot be used for parts, it is the slide break. `- - -` and
  `* * *` (with spaces) are thematic breaks too, and so are parts.
- Parts need no meta of their own. A layout puts them in its columns: in
  `comparison`, start each part with a `###` heading; in
  `content-with-caption`, part 1 is the caption and part 2 the content.

## Layouts

Every slide gets one of the theme's layouts. A layout is a set of regions
(boxes) on the slide, and decides which content goes in which region. The
deck never says where things go; it only says what they are.

### The automatic choice

Without a directive, the theme picks a layout from the content of the slide
(see [Which slides get a layout](themes.md#which-slides-get-a-layout)). This
is what the built-in themes do.
The rules are tried in this order, and the first one that matches wins:

| Order | The slide                                                          | Layout        |
| ----- | ------------------------------------------------------------------ | ------------- |
| 1     | is the first slide                                                 | `title-slide` |
| 2     | has only a heading (of any level)                                  | `section-header` |
| 3     | has three parts                                                    | `three-content` |
| 4     | has two or more parts                                              | `two-content` |
| 5     | has pictures, and besides a heading nothing else                   | `image`       |
| 6     | has pictures and other content                                     | `image-right` |
| 7     | has one quote, and besides a heading nothing else                  | `quote`       |
| 8     | anything else                                                      | `title-and-content` |

"Pictures" are [pictures on a paragraph of their own](#pictures), at the
top level of the slide. Speaker notes do not count as content.

Another theme may choose otherwise: its layouts say what slides they are for.

### Naming a layout

A slide names its layout in its [meta](#slide-meta):

```markdown
---
layout: image-left
---

## Our office

![The office](office.jpg)

Five minutes from the station.
```

- `layout` and the name are not case-sensitive. Names consist of letters,
  digits, `-` and `_`.
- A name the theme does not have gives the layout the theme has for any slide, and a warning.
- The name, perhaps with a [style](#styles-of-a-layout), is all a deck says
  about where things go on a slide. It names a layout of the theme; it cannot
  describe one. Change the theme, and the slide gets the new theme's layout
  of that name.
- A deck from Marpit may name it with a comment, `<!-- layout: name -->`,
  anywhere on the slide. The meta wins over the comment.

In the app, the Layout button in the toolbar (and Slide, Layout) shows the
layout of the current slide and lists the theme's layouts, each with a small
picture of its regions and colours. The theme also decides the order and the
headings they are under. Picking one writes `layout:` in the slide meta;
picking Automatic removes it.

### Styles of a layout

A layout can have styles: variants that the theme gives a name (see
[Styles](themes.md#styles-style)). A slide picks one with `style`:

```markdown
---
layout: image-left
style: width-33
---
```

The built-in themes have these:

| Layout                      | Style      | The pictures cover             |
| --------------------------- | ---------- | ------------------------------ |
| `image-left`, `image-right` | `width-33` | a third of the slide           |
|                             | `width-50` | half of it, as without a style |

- `style` also works without `layout`: it is then a style of the layout that
  the slide gets by its content.
- A slide can have more styles, divided by spaces: `style: width-33 dark`, in
  a theme that has both.
- A style that the layout does not have is ignored, with a warning that lists
  the ones it has.
- `style` is for one slide: there is no style for the whole deck.

In the app, Style in the property grid lists the styles of the slide's
layout. Picking another layout drops a style that it does not have.

### The layouts of the built-in themes

The built-in themes have the layouts of PowerPoint, by the same names, and
the slide types of Marp.

| Layout                 | What it shows                                                                    |
| ---------------------- | -------------------------------------------------------------------------------- |
| **PowerPoint**         |                                                                                  |
| `title-slide`          | The title of the deck: heading, subtitle, author and date, on the accent colour. |
| `title-and-content`    | A heading and the content below it.                                              |
| `section-header`       | The start of a section: a large centered heading, with optional text below it.   |
| `two-content`          | A heading and two parts side by side.                                            |
| `comparison`           | Two parts side by side, each starting with its own `###` heading.                |
| `title-only`           | Only the heading; other content is left out.                                     |
| `blank`                | All content in one large region, without a separate title.                       |
| `content-with-caption` | The heading and part 1 small on the left, part 2 large on the right.             |
| `picture-with-caption` | The heading and text on the left, the pictures covering the rest.                |
| **Marp**               |                                                                                  |
| `image`                | `![bg]`: the pictures covering the slide, with the heading on a dark band.       |
| `image-left`           | `![bg left]`: the picture covering the left half, or a third with `style: width-33`, the text on the right. |
| `image-right`          | `![bg right]`: the text on the left, the picture covering the right half, or a third with `style: width-33`. |
| `lead`                 | `class: lead`: all content centered on the slide.                                |
| **More**               |                                                                                  |
| `three-content`        | A heading and three parts side by side.                                          |
| `quote`                | A quote, large and centered.                                                     |

All but `title-slide`, `image` and `picture-with-caption` show the footer, and
all but `title-slide` and `image` the slide number. Pictures in the `image`
layouts and `picture-with-caption` cover their region edge to edge, cut off
where they do not fit, as Marpit's background pictures do.

## Speaker notes

The speaker notes of a slide are the `notes` field of its
[meta](#slide-meta):

```markdown
---
notes: |
  Q3 was lower because of the summer.
  Mention the new contract with the city.
---

## Revenue

![Revenue per quarter](revenue.svg)
```

- Notes are shown below the preview in the app (View, Speaker notes) and in
  the speaker view of an HTML export. They are never on the slide, in the
  presentation or in the PDF. An HTML export contains them, unless it is
  made without speaker notes (a file type in the save dialog, or
  `deck4win-cli -no-notes`).
- For decks from Marpit, HTML comments on their own lines are notes too
  (except a layout comment); they come after the `notes` field. A comment
  inside a paragraph is left out.

## Animations

When presenting (in the app and in an HTML export), slides can come in
with a transition, and lists can build: their items appear one at a time.
The preview, the PDF and the PNGs always show the whole slide.

**Transitions.** `none`, `fade`, `push` (the new slide pushes the old one
out to the left), `wipe` (the new slide is uncovered from the left) and
`zoom` (the new slide grows in from the middle). A slide gets, in this
order of preference:

1. the `transition` of its [meta](#slide-meta);
2. the `transition` of the document meta, for all slides (in the app: the
   Deck section of the property grid);
3. the theme's `transition` (see [Themes](themes.md#the-slide-slide)); the
   built-in themes have none.

The duration may follow the name:
`transition: fade 0.6s` (or `600ms`). Without it a transition takes 0.4s.
Going back plays the transition of the slide you leave, in reverse.

**Builds.** A list builds when it is written with `*` bullets, or numbered
with `1)` instead of `1.`, as in Marpit:

```markdown
* Appears first
* Then this
  * and this, nested
* Last
```

`build` says how the points of all lists of a slide come in, and in the
document meta, of all lists of the deck:

| `build`  | The points                                                    |
| -------- | ------------------------------------------------------------- |
| `no`     | are all there at once (the default)                           |
| `appear` | appear one by one, at once                                    |
| `fade`   | fade in one by one (`yes` is the same)                         |
| `slide`  | slide in from the left one by one, fading in as they come     |

A slide's `build` overrides the deck's: `build: no` on one slide of a deck
with `build: slide` shows that slide at once. Lists written with `*` or
`1)` build with the deck's or the slide's kind, or fade when neither sets
one. In the app, both are in the property grid, under Slide and under Deck.
The next key (→, Space, a click) shows the next
item; when all are shown it goes to the next slide. Going back hides the
items again, one by one; going back to a previous slide shows it whole. In
the speaker view of an HTML export, the items still to come are shown
faintly.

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
| `- item`, `* item`, `+ item`             | a bullet list (`*` builds)        | `ul`, `li`     |
| `1. item`, `1) item`                     | a numbered list (`1)` builds)     | `ol`, `li`     |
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
| quote     | only a quote     |         2 |
| blank     | never            |         1 |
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

A picture can stand in a line of text, `see ![this](x.png) here`, or **on a
paragraph of its own**. Only a picture on a paragraph of its own can be the
picture of a layout, such as `image-right`:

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
- **Layouts with an `images` region** (`image`, `image-right`,
  `image-left`): the first picture on a paragraph of its own is taken out of
  the text and fills that region. A theme can let more pictures in it with
  `max-images`. All other pictures stay in the text.
- **Height:** a picture in the text is two lines of that text high. Another
  height is a number of lines in its title: `![Sales](chart.svg "5 lines")`, or
  `"1 line"` for an icon.
  The width follows, and a picture or a row that is too wide is made smaller.
- **Place in the line:** a picture is on the bottom of its line, and rises
  above it when it is higher. With `top` or `middle` in the title it is at the
  top or in the middle of the text next to it:
  `![Sales](chart.svg "3 lines, middle")`, or only `"middle"`. In a row it is the place next to the highest
  picture.
- In the app, select a picture in the text to change its height and its place
  in the property grid, under Image.
- Any other title is ignored. A picture in an `images` region fills it, with
  any height. How a height and a place look is up to the theme, see
  [`img`](themes.md#img).
- Changes to a picture file show in the app when you switch back to it.

## What a deck cannot do

The strict line between content and look is the point of deck4win, so a
deck has no way to:

- set a colour, a font, a text size or a position;
- add a class or CSS to a slide or an element (a slide can only pick a
  [style](#styles-of-a-layout) that the theme has for its layout);
- give a slide a background colour (a layout or a style of the theme can: see
  [Backgrounds](themes.md#backgrounds));
- size or place a picture, other than by its [height in lines and its place
  in the line](#pictures);
- use HTML: HTML blocks and inline HTML are left out (comments are notes).

What a deck can do instead: choose the theme (`theme:`), pass values to it
(front matter), name a layout and a style for one slide (`layout:` and
`style:` in its meta), give it a picture as `background:`, choose transitions
and builds, and structure its content with headings, parts, lists and pictures. When a slide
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
| `slide N: the theme has no layout "x"`          | The slide meta names a layout the theme does not have.                     |
| `slide N: layout x has no style "y"`            | The slide meta names a style that the theme does not have for the layout.  |
| `slide N: slide meta: unknown transition "x"`  | Not one of `none`, `fade`, `push`, `wipe`, `zoom` or a duration (also for the front matter and the theme). |
| `slide N: the content does not fit in region .x`| Even at 30% the content is too large; split the slide.                      |
| `slide N: layout x has no region for the body`  | The named layout has nowhere to show the content (a theme problem).        |
| `slide N: more parts than layout x has columns` | Extra parts were joined into the last column.                              |
| `picture x: ...`                                | A picture could not be read, or is on the web.                             |
| `theme.css:12: ...`                             | A problem in the theme, with its file and line; see [Themes](themes.md).    |

## A complete example

[`examples/demo.md`](../examples/demo.md) is a short tour.
[`examples/showcase.md`](../examples/showcase.md) uses every layout of the
built-in themes, every transition and every kind of build, with deck
defaults and slide overrides; [`examples/builds.md`](../examples/builds.md)
is a smaller deck about builds. Open them in deck4win, or render them:

```sh
deck4win-cli examples/demo.md demo.pdf
deck4win-cli examples/showcase.md showcase.html
deck4win-cli -theme paper examples/demo.md demo-paper.pdf
```
