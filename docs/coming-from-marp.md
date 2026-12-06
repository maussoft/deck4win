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
| Slides at headings | `headingDivider` directive [^dir] | no |
| Front matter | YAML, holds directives [^dir] | `key: value` pairs, values for the theme |
| Directives | global and local, in front matter or comments, `_` for one slide [^dir] | `<!-- layout: name -->` only |
| Presenter notes | HTML comments that are not directives [^usage] | HTML comments that are not the layout directive |
| Header and footer | `header`, `footer` directives, with Markdown [^dir] | regions with templates, such as `content: "{footer}"` |
| Page numbers | `paginate` directive, styled with `section::after` [^dir] [^theme] | a region with `content: "{page} / {pages}"` |
| Per-slide look | `class`, `backgroundColor`, `color`, `style` ... [^dir] | a layout of the theme, named on the slide |
| Picture size | `![w:200 h:100](x.png)` [^img] | decided by the layout |
| Background pictures | `![bg](x.jpg)`, split `![bg left](x.jpg)` [^img] | `background` in a layout of the theme; or the `image` layouts |
| Picture filters | `![sepia blur:5px](x.png)` [^img] | no |
| Lists appearing one by one | `*` bullets [^frag] | no; `*` is an ordinary bullet |
| Theme | CSS with `/* @theme name */`, styles `section` [^theme] | a CSS dialect with regions and `@layout`, see [Themes](themes.md) |
| Theme name | the `@theme` comment [^theme] | the file name |
| Slide size | `width` and `height` of `section` [^theme] | `width` and `height` of `@slide` (or `section`) |
| Importing themes | `@import 'base';` [^theme] | `@import "base";` |
| Output | HTML and CSS, for an app to show [^usage] | the app, PDF and PNG |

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

deck4win has one directive, `<!-- layout: name -->`, for one slide. The front
matter holds values, not settings: `theme` picks the theme, and all other
keys are text that the theme may show.

**Moving a deck:**

| Marpit                                   | In deck4win                                                                                         |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `theme: name`                            | `theme: name` in the front matter, with a deck4win theme of that name                               |
| `paginate: true`                         | remove; the theme shows page numbers (the built-in themes do)                                      |
| `_paginate: false` on the title slide    | remove; the theme's `title` layout leaves the number out (the built-in one does)                    |
| `header: text`, `footer: text`           | keep `footer:` (or any key) in the front matter; the theme shows it with `content: "{footer}"`       |
| `class: lead` on a slide                 | a layout: `<!-- layout: lead -->`, with `@layout lead` in the theme                                 |
| `backgroundColor`, `color`, `backgroundImage` | a layout with that `background` and `color` in the theme                                       |
| `style: ...`                             | move the CSS into the theme                                                                         |
| `headingDivider: 2`                      | `---` before every `##`                                                                             |

Comments that held directives must go: in deck4win every comment that is
not a layout directive is a speaker note, so `<!-- paginate: true -->` would
show up in your notes.

## Speaker notes

Both treat HTML comments as presenter notes. In Marpit, comments that are
parsed as directives are not notes
([Usage](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/usage.md#presenter-notes),
[Directives](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/directives.md#html-comment)).
In deck4win only the layout directive is not a note. Notes carry over as
they are.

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
| `![w:300](chart.png)`                   | `![Revenue chart](chart.png)`; the layout sizes it                                   |
| `![bg](photo.jpg)` with a heading       | the picture alone on the slide gets the `image` layout: full slide, heading on a band |
| `![bg right](photo.jpg)` with text      | text and a picture get the `image-right` layout                                      |
| `![bg left](photo.jpg)` with text       | `<!-- layout: image-left -->`                                                        |
| `![bg](texture.png)` as decoration      | a `background: url(texture.png)` in the theme, on a layout                            |
| `![sepia](photo.jpg)`                   | edit the picture                                                                     |

Leftover keywords do no harm: `![bg](photo.jpg)` shows the photo, with "bg"
as its description.

## Lists

In Marpit, a bullet list written with `*` is a fragmented list, whose items
appear one by one
([Fragmented list](https://github.com/marp-team/marpit/blob/9f2075143a56bba189730bf04b037450320941a0/docs/fragmented-list.md)).
deck4win shows every slide whole: `*`, `-` and `+` are all ordinary bullets.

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
- `section.lead` and other classes become `@layout lead`;
- selectors with combinators (`section > h1`, `ul ul`) become element rules,
  possibly per region (`.title h1`);
- the `/* @theme name */` comment can stay, it is a comment; the name of a
  deck4win theme is its file name.

A Marpit theme loads in deck4win as it is. Selectors with combinators or
classes (`section > h1`, `section.lead h1`) give a warning with their line,
which makes a good list of what to change. Rules for elements deck4win does
not have (`header`, `footer`, `section::after`) and unknown properties
(`position`, `display: flex`) are skipped without a warning.
