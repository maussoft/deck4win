# Coming from Marp

deck4win is not built on [Marpit](https://marpit.marp.app/) or
[Marp](https://marp.app/), and does not use any of their code. It is its own
format with its own engine. But decks for both are Markdown files with `---`
between slides, and a few conventions are the same on purpose, so that
moving a deck from one to the other is mostly mechanical.

The difference is in where the look lives. In Marpit, a deck can style its
slides: directives set backgrounds, colours, classes and CSS, and the image
syntax sizes and filters pictures. In deck4win a deck cannot do any of that.
Everything about the look is in the theme, and a slide can only name one of
the theme's layouts.

Sources: everything said here about Marpit is from its documentation, as
it was in the Marpit repository at commit
[`9f20751`](https://github.com/marp-team/marpit/tree/9f2075143a56bba189730bf04b037450320941a0/docs)
(of 30 September 2026, the latest when this page was written in December 2026).
Each section links the page it is based on. The same pages
are published at [marpit.marp.app](https://marpit.marp.app/).

## At a glance

| | Marpit | deck4win |
| --- | --- | --- |
| Slide break | any horizontal ruler: `---`, `***`, `___`, `- - -` [^md] | only a line of `---` |
| `***` and `___` | slide breaks [^md] | [parts](decks.md#parts) of one slide, for columns |
| Slides at headings | `headingDivider` directive [^dir] | `split: 2` in the front matter |
| Front matter | YAML, holds directives [^dir] | `key: value` pairs, values for the theme |
| Directives | global and local, in front matter or comments, `_` for one slide [^dir] | a front matter per slide, with `layout`, `style`, `transition`, `build` and `notes` |
| Presenter notes | HTML comments that are not directives [^usage] | the `notes` field of a slide; HTML comments too |
| Header and footer | `header`, `footer` directives, with Markdown [^dir] | regions with templates, such as `content: "{footer}"` |
| Page numbers | `paginate` directive, styled with `section::after` [^dir] [^theme] | a region with `content: "{page} / {pages}"` |
| Per-slide look | `class`, `backgroundColor`, `color`, `style` ... [^dir] | a layout of the theme, and a style of that layout, named on the slide |
| Picture size | `![w:200 h:100](x.png)` [^img] | decided by the layout, or a height in lines of text: `![](x.png "5 lines")` |
| Background pictures | `![bg](x.jpg)`, split `![bg left](x.jpg)`, `![bg left:33%](x.jpg)` [^img] | the `image`, `image-left` and `image-right` layouts, which cover their half edge to edge |
| Picture filters | `![sepia blur:5px](x.png)` [^img] | no |
| Lists appearing one by one | `*` bullets [^frag] | the same: `*` bullets and `1)` numbers build; or `build: yes` |
| Transitions | `transition` directive, in Marp CLI | `transition: fade` in the front matter, a slide's or the deck's |
| Theme | CSS with `/* @theme name */`, styles `section` [^theme] | a CSS dialect with regions and `@layout`, see [Themes](themes.md) |
| Theme name | the `@theme` comment [^theme] | the file name |
| Slide size | `width` and `height` of `section` [^theme] | `width` and `height` of `@slide` (or `section`) |
| Importing themes | `@import 'base';` [^theme] | `@import "base";` |
| Output | HTML and CSS, for an app to show [^usage] | the app, PDF, PNG and one HTML file |

[^md]: [Marpit Markdown](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/markdown.md), "How to write slides?"
[^dir]: [Directives](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/directives.md)
[^usage]: [Usage](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/usage.md), "Presenter notes"
[^img]: [Image syntax](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/image-syntax.md)
[^frag]: [Fragmented list](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/fragmented-list.md)
[^theme]: [Theme CSS](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/theme-css.md)

## Slides and parts

Marpit "splits pages of the slide deck by horizontal ruler", and names
`---`, `***`, `___` and `- - -` as rulers that all work
([Marpit Markdown](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/markdown.md)).
deck4win splits slides only at lines of exactly `---`, and uses the other
rulers to divide a slide into [parts](decks.md#parts), which layouts put
side by side.

**Moving a deck:** replace `***`, `___` and `- - -` slide breaks with
`---`. Marpit notes that an empty line may be needed before `---`; deck4win
does not need one, but a line of text directly above `---` is not a heading
in deck4win (see [Slides](decks.md#slides)).

`headingDivider`, which starts a new slide at every heading of a level
([Directives](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/directives.md#heading-divider)),
has no counterpart: put a `---` before those headings.

## Front matter and directives

In Marpit, the front matter is YAML and holds
[directives](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/directives.md),
which can also be written in HTML comments. Global directives (`theme`,
`style`, `headingDivider`, `lang`) apply to the deck; local directives
(`paginate`, `header`, `footer`, `class`, `backgroundColor`,
`backgroundImage`, `backgroundPosition`, `backgroundRepeat`,
`backgroundSize`, `color`) apply to a slide and the slides after it, or, with
a `_` in front of the name, to one slide.

deck4win has no directives. The front matter of the deck holds values:
`theme` picks the theme, `transition` and `build` set the animations, and
all other keys are text that the theme may show. Every slide can have a
front matter of its own, right after its `---`, with `layout`,
`transition`, `build` and `notes` (see [Slide meta](decks.md#slide-meta)).
These apply to that slide only, like Marpit's `_` directives; in the
document's front matter they are the default for every slide. Nothing
carries over from one slide to the following ones, as Marpit's local
directives do.

**Moving a deck:**

| Marpit                                   | In deck4win                                                                                         |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `theme: name`                            | `theme: name` in the front matter, with a deck4win theme of that name                               |
| `paginate: true`                         | remove; the theme shows page numbers (the built-in themes do)                                      |
| `_paginate: false` / `skip` on a slide   | `numbering: hide` / `skip` in the slide's front matter; the `title-slide` layout leaves the number out anyway |
| `header: text`, `footer: text`           | `header:` and `footer:` in the front matter, and in a slide's to change them for that slide        |
| `backgroundImage: url(x.jpg)`            | `background: x.jpg`, in the front matter or a slide's                                              |
| `lang: nl`                               | `lang: nl` in the front matter                                                                      |
| `class: lead` on a slide                 | `layout: lead` in the slide's front matter (the built-in themes have it)                            |
| `backgroundColor`, `color`, `backgroundImage` | a layout with that `background` and `color` in the theme                                       |
| `style: ...`                             | move the CSS into the theme                                                                         |
| `headingDivider: 2`                      | `---` before every `##`                                                                             |

Comments that held directives must go: in deck4win every comment that is
not a layout comment is a speaker note, so `<!-- paginate: true -->` would
show up in your notes. `<!-- layout: name -->` still works, but `layout:`
in the slide's front matter is the deck4win way.

## Speaker notes

Both treat HTML comments as presenter notes. In Marpit, comments that are
parsed as directives are not notes
([Usage](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/usage.md#presenter-notes),
[Directives](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/directives.md#html-comment)).
In deck4win only a layout comment is not a note. Notes carry over as they
are; the deck4win way is the `notes` field of a slide's front matter.

## Pictures

Marpit extends the Markdown picture syntax with keywords in the alt text:
sizes (`w:200`, `height:30cm`), filters (`sepia`, `blur:5px`), and `bg`
for slide backgrounds, with sizes (`bg contain`, `bg 150%`) and split
backgrounds (`bg left`)
([Image syntax](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/image-syntax.md)).

deck4win reads the alt text only as a description. The layout decides
where a picture goes and how large it is:

| Marpit                                  | In deck4win                                                                          |
| --------------------------------------- | ------------------------------------------------------------------------------------ |
| `![w:300](chart.png)`                   | `![Revenue chart](chart.png "5 lines")`: a height in lines of text, or let a layout size it |
| `![bg](photo.jpg)` with a heading       | the picture alone on the slide gets the `image` layout: full slide, heading on a band |
| `![bg right](photo.jpg)` with text      | text and a picture get the `image-right` layout: the picture covers the right half   |
| `![bg left](photo.jpg)` with text       | `layout: image-left` in the slide's front matter                      |
| `![bg left:33%](photo.jpg)`             | `layout: image-left` with `style: width-33`; the theme decides which widths there are |
| `![bg](texture.png)` as decoration      | a `background: url(texture.png)` in the theme, on a layout                            |
| `![sepia](photo.jpg)`                   | edit the picture                                                                     |

Leftover keywords do no harm: `![bg](photo.jpg)` shows the photo, with "bg"
as its description.

## Lists

In Marpit, a bullet list written with `*` is a fragmented list, whose items
appear one by one
([Fragmented list](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/fragmented-list.md)).
deck4win does the same, and numbered lists written with `1)` build too, as
in Marpit. `build: yes` in a slide's front matter makes all its lists build.
The preview, the PDF and the PNGs show the slide whole.

## Themes

A Marpit theme is ordinary CSS for the HTML that Marpit makes: every slide
is a `<section>`, `:root` means the section, and the theme needs a
`/* @theme name */` comment
([Theme CSS](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/theme-css.md)).
Headers, footers and page numbers are elements (`header`, `footer`,
`section::after`) that the theme places, for example with
`position: absolute`.

A deck4win theme is not CSS for HTML. It uses CSS syntax, properties, units
and colours, but places content in [regions](themes.md#regions), fixed boxes
grouped into [layouts](themes.md#layouts-layout). See [Themes](themes.md).

**Moving a theme:** the parts that carry over almost as they are:

- the `section` or `:root` rule: deck4win reads both as `@slide`, with
  `width`, `height`, `background`, `color`, `font-family`, `font-size`,
  `line-height` and custom properties;
- element rules for `h1` to `h6`, `p`, `ul`, `ol`, `li`, `blockquote`,
  `pre`, `code`, `a`, `strong`, `em`, `table`, `th` and `td`, as far as they
  use [supported properties](themes.md#reference);
- `@import` of another theme, and `@font-face` with a TrueType font.

What must be rewritten:

- positions: padding on `section` and `position: absolute` for header and
  footer become regions with `left`, `top`, `width` and `height`;
- `section::after` for page numbers becomes a region with
  `content: "{page} / {pages}"`;
- `section.lead` and other classes become `@layout lead`, or a `@style` in a
  layout when they are a variant of it;
- selectors with combinators (`section > h1`, `ul ul`) become element rules,
  possibly per region (`.title h1`);
- the `/* @theme name */` comment can stay, it is a comment; the name of a
  deck4win theme is its file name.

A Marpit theme loads in deck4win as it is. Selectors with combinators or
classes (`section > h1`, `section.lead h1`) give a warning with their line,
which makes a good list of what to change. Rules for elements deck4win does
not have (`header`, `footer`, `section::after`) and unknown properties
(`position`, `display: flex`) are skipped without a warning.
