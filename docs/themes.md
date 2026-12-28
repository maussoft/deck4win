# Themes

A theme decides everything about how a deck looks: the size of the slides,
the fonts and colours, where the title goes, how many columns there are, what
is on every slide. A deck only has content (see [Writing decks](decks.md)),
so the same deck looks completely different with another theme.

A theme is a CSS file, in a small dialect of CSS made for slides. If you know
CSS, most of it will look familiar: the same syntax, the same properties,
the same units and colours. What is different is how things are placed.
There is no flow layout of boxes, no floats, no flexbox and no grid. Instead
a theme places **regions**, fixed boxes on the slide, and decides what part
of the slide's content goes in each. Sets of regions are **layouts**, and a
layout can have **styles**, small variants of it.

- [Quick start](#quick-start)
- [Where themes live](#where-themes-live)
- [Overview of a theme](#overview-of-a-theme)
- [Syntax](#syntax)
- [The slide: `@slide`](#the-slide-slide)
- [Custom properties](#custom-properties)
- [Regions](#regions)
- [Region content](#region-content)
- [Templates](#templates)
- [Layouts: `@layout`](#layouts-layout)
- [Styles: `@style`](#styles-style)
- [Elements](#elements)
- [How styles combine](#how-styles-combine)
- [Text properties](#text-properties)
- [Box properties](#box-properties)
- [Element reference](#element-reference)
- [Backgrounds](#backgrounds)
- [Pictures](#pictures)
- [Fitting content](#fitting-content)
- [Values](#values)
- [Fonts](#fonts)
- [Building on a theme: `@import`](#building-on-a-theme-import)
- [The built-in themes](#the-built-in-themes)
- [A theme from scratch](#a-theme-from-scratch)
- [Checking a theme](#checking-a-theme)
- [Reference](#reference)

## Quick start

The quickest way to a theme of your own is to change a built-in one:

1. Open a deck and choose Theme, Customize theme. deck4win copies the
   current built-in theme (say `default.css`) next to the deck and opens it
   in your editor.
2. Change the custom properties at the top, `--accent`, `--font` and so on,
   and save. The preview follows when you switch back to deck4win (or press
   Ctrl+R).

A theme that only changes a few things is better written as an addition to
a built-in theme. This is the whole of a theme that gives the default theme
other colours and a logo:

```css
@import "default";

@slide {
  --accent: #c2410c;
  --title-background: #7c2d12;
  --font: "Aptos", "Segoe UI", sans-serif;
}

.logo {
  content: url(logo.png);
  right: 48px; top: 36px; width: 140px; height: 48px;
  text-align: right;
}

@layout title-slide {
  .logo { display: none; }
}
```

Save it as `brand.css` next to the deck (with `logo.png` beside it), and
write `theme: brand` in the deck's front matter.

## Where themes live

A deck names its theme in its front matter, `theme: name`, and deck4win looks
for `name.css` in:

1. the folder of the deck;
2. the `themes` folder next to the deck;
3. `%APPDATA%\deck4win\themes`, for themes that many decks use;
4. the built-in themes: `default`, `dark` and `paper`.

A `theme:` value with `.css`, `/` or `\` in it is a path relative to the
deck. Without `theme:` a deck uses `default`. See
[Choosing a theme](decks.md#choosing-a-theme) for details.

Pictures and fonts that a theme uses with `url(...)` are relative to the
theme file, so a theme can be a folder with its pictures and fonts that you
copy around as a whole. [The .decktheme file](theme-file.md) (draft) makes
that folder a package with a name and a version, in one file.

## Overview of a theme

```css
/* 1. Build on another theme (optional). */
@import "default";

/* 2. Fonts that come with the theme (optional). */
@font-face { font-family: "Brand Sans"; src: url(fonts/BrandSans.ttf); }

/* 3. The slide: its size, its defaults, and custom properties. */
@slide {
  --accent: #0f6cbd;
  width: 1280px;
  height: 720px;
  background: white;
  font-family: "Brand Sans", sans-serif;
  font-size: 30px;
  color: #1f2328;
}

/* 4. Elements: how headings, lists, code ... look. */
h2 { font-size: 46px; color: var(--accent); }
li::marker { color: var(--accent); }

/* 5. Regions on every slide. */
.footer { content: "{footer}"; left: 64px; bottom: 16px; width: 800px; height: 40px; font-size: 18px; }

/* 6. Layouts: regions, and what goes in them. */
@layout title-and-content {
  for: any;                       /* the slides that get it */
  .title { content: title; left: 64px; top: 40px; width: 1152px; height: 112px; vertical-align: bottom; }
  .body  { content: body;  left: 64px; top: 176px; width: 1152px; height: 476px; }
}
```

The order of the parts is free, but later declarations win over earlier
ones, as in CSS.

## Syntax

The syntax is that of CSS:

```css
/* A comment. */
selector, other-selector {
  property: value;
  --custom-property: value;
}
@at-rule prelude { ... }
@statement prelude;
```

- Comments are `/* ... */`. There are no `//` comments.
- Property names are not case-sensitive; custom property names (`--name`)
  are.
- Strings can be in double or single quotes. Inside a string, `;`, `{` and
  `}` are text.
- `!important` is allowed and ignored: the order of the rules decides.
- Unknown properties are ignored without a warning, so a theme can contain
  CSS meant for other tools. Unknown selectors and at-rules, and syntax
  errors, give a [warning](#checking-a-theme) with the file and line.

### Selectors

Only these selectors exist:

| Selector          | Selects                                                  | Example            |
| ----------------- | -------------------------------------------------------- | ------------------ |
| `@slide`          | the slide itself (also written `:root` or `section`)     | `@slide { ... }`   |
| `element`         | an element of the content, in any region                 | `h1`, `li::marker` |
| `.region`         | a region: defines it, or adds to it                      | `.title`           |
| `.region element` | an element in one region only                            | `.title h1`        |

A rule may list several selectors with commas: `h1, h2, h3 { ... }`.

There are no other combinators (`>`, `+`, `~`), no classes on elements except
those of [pictures](#img), no ids, no attribute selectors and no
pseudo-classes. `ul li`, `.a .b`, `h1:first-child` and the like give a
warning and are skipped.

Rules can only be nested inside `@layout` (see [Layouts](#layouts-layout))
and inside a `@style` in it (see [Styles](#styles-style)).

## The slide: `@slide`

`@slide` sets the size of the slides and the defaults for all text on them.
`:root` and `section` are other names for `@slide`, so themes written for
other tools need fewer changes; use one of the three.

```css
@slide {
  width: 1280px;
  height: 720px;
  background: #ffffff;
  color: #1f2328;
  font-family: "Segoe UI", Arial, sans-serif;
  font-size: 30px;
  line-height: 1.35;
}
```

| Property           | Does                                                                                         |
| ------------------ | -------------------------------------------------------------------------------------------- |
| `width`, `height`  | The size of a slide in px (or pt). Default 1280 by 720. Everything is drawn in these units.  |
| `background` ...   | The background of every slide: see [Backgrounds](#backgrounds).                               |
| text properties    | The defaults for all text: see [Text properties](#text-properties).                          |
| `max-images`       | In a `@layout` or `@style`: how many pictures go to its `images` region, 1 by default. The next ones stay in the text. |
| `for`              | In a `@layout`: the slides that get the layout when they name none, see [Which slides get a layout](#which-slides-get-a-layout). |
| `group`            | In a `@layout`: the heading the layout is under in the Layout menu, such as `"Reports"`. It is not inherited with `extends`. Layouts without a group are under the name of the theme. |
| `transition`       | How slides come in when presenting: `none`, `fade`, `push`, `wipe` or `zoom`, with an optional duration (`fade 0.6s`). In a `@layout`, for the slides of that layout. A deck can override it, see [Animations](decks.md#animations). |
| `--name`           | Custom properties: see below.                                                                |

The slide size sets the shape of the slides (16:9 for 1280 by 720, 4:3 for
1024 by 768) and the unit of everything else: a 30px font on a 1280px wide
slide is as large, relative to the slide, on any screen. The PDF page is the
slide size at 0.75pt per px: a 1280 by 720 slide is a 960 by 540pt page
(13.33 by 7.5 inches, the size of a PowerPoint widescreen slide).

Several `@slide` rules are merged, the later ones winning per property.

Before the theme's `@slide`, text is 28px `sans-serif` in black, with a
line height of 1.3, aligned left.

## Custom properties

Properties whose name starts with `--` are custom properties: values you
name once and use anywhere with `var()`.

```css
@slide {
  --accent: #0f6cbd;
  --gap: 64px;
  --font: "Segoe UI", sans-serif;
  font-family: var(--font);
}
h1 { color: var(--accent); }
.body { left: var(--gap); }
blockquote { border-left: 6px solid var(--accent, black); }
```

- Custom properties are defined in `@slide` (or `:root` or `section`), or
  directly in a `@layout`, where they override the slide's for that layout.
  A `--name` in any other rule is not a custom property.
- `var(--name)` can be used in any value, also as part of it:
  `border-left: 6px solid var(--accent)`.
- `var(--name, fallback)` uses the fallback when `--name` is not defined.
- A custom property can use other custom properties:
  `--heading-font: var(--font)`.

Custom properties are what makes a theme easy to adapt: the built-in
themes use them for every colour and font, and a theme that imports them
mostly only sets new values (see [The built-in themes](#the-built-in-themes)).

## Regions

A region is a box on the slide with a name. It is defined by a rule with
the name as a class selector, and has a position, a size and usually some
content:

```css
.title {
  content: title;
  left: 64px; top: 40px; width: 1152px; height: 112px;
  vertical-align: bottom;
}
```

### Position and size

| Property  | Is                                                  |
| --------- | --------------------------------------------------- |
| `left`    | the distance from the left edge of the slide        |
| `top`     | the distance from the top edge                      |
| `right`   | the distance from the right edge                    |
| `bottom`  | the distance from the bottom edge                   |
| `width`   | the width                                           |
| `height`  | the height                                          |

Horizontally, two of `left`, `width` and `right` place the region. When
fewer are given:

| Given              | The region                                     |
| ------------------ | ---------------------------------------------- |
| `left` and `width` | starts at `left`, is `width` wide              |
| `left` and `right` | runs from `left` to `right`                    |
| `width` and `right`| ends at `right`, is `width` wide               |
| only `left`        | runs from `left` to the right edge             |
| only `right`       | runs from the left edge to `right`             |
| only `width`       | starts at the left edge                        |
| none               | is as wide as the slide                        |

Vertically, `top`, `height` and `bottom` work the same way. Percentages are
of the slide's width (for `left`, `width`, `right`) or height (for `top`,
`height`, `bottom`); `em` and `rem` are the slide's font size. So
`left: 0; top: 0; width: 100%; height: 100%` covers the slide.

Regions may overlap. They are drawn in order, so a later region is on top of
an earlier one: first the regions outside layouts, in the order the theme
defines them, then the regions of the layout (those of the layout it extends
first), then regions that only its styles have.

### Region properties

| Property          | Values                                                | Does                                                                                   |
| ----------------- | ----------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `content`         | see [Region content](#region-content)                 | what is shown in the region                                                            |
| `display`         | `none`                                                | removes the region (in a layout, see [Layouts](#layouts-layout))                       |
| `padding`         | 1 to 4 lengths                                        | space between the edge of the region and its content                                   |
| `background`      | a colour, `url(...)`, or both                         | see [Backgrounds](#backgrounds)                                                        |
| `background-color`, `background-image`, `background-size` | | see [Backgrounds](#backgrounds)                                                     |
| `border-radius`   | a length                                              | rounds the corners of the background colour                                            |
| `vertical-align`  | `top` (default), `middle` (or `center`), `bottom`     | where the content goes when it is less high than the region                            |
| `text-align`      | `left`, `center`, `right`                             | aligns the text, and a picture that is narrower than the region                         |
| `fit`             | `auto` (default), `none`                              | `none` does not make content smaller when it does not fit (see [Fitting content](#fitting-content)) |
| `object-fit`      | `contain` (default), `cover`, `fill`                  | how pictures fill the region, for `content: images` and `url(...)`                     |
| `gap`             | a length, default 16px                                | the space between pictures, for `content: images`                                      |
| text properties   |                                                       | the defaults for the text in the region, see [Text properties](#text-properties)      |

Regions have no border; for a line, use a narrow region with a background
(as the `.rule` of the built-in title layout does), or a border on an element.

### Defining a region in parts

A rule for a region that already exists adds to it: its declarations are
merged, the later ones winning. So a layout or a theme that imports another
can change one property of a region and keep the rest:

```css
.footer { content: "{footer}"; left: 64px; top: 664px; width: 860px; height: 40px; font-size: 18px; }
.footer { color: #888; }                 /* same region, now grey */
@layout two-content { .footer { width: 500px; } }  /* narrower in one layout */
```

## Region content

`content` says what a region shows. One deck slide is divided over the
regions of its layout:

| `content`             | Shows                                                                                             |
| --------------------- | ------------------------------------------------------------------------------------------------- |
| `title`               | the heading the slide starts with                                                                 |
| `body`                | the rest of the slide: everything that is not in the title region (or in the images region)       |
| `part 1`, `part 2`... | one part of the slide (parts are divided by `***`); also written `part(1)`                       |
| `images`              | the pictures of the slide, taken out of the text                                                  |
| `"text"`              | a [template](#templates): text with values of the front matter, the slide number and the like    |
| `url(file.png)`       | a picture that belongs to the theme, such as a logo                                               |
| no `content`, `none`  | nothing: the region is a shape, only its background                                               |

How a slide is divided, step by step:

1. **Title.** When the layout has a `title` region and the slide starts with
   a heading, that heading goes to the title region. Otherwise the heading
   stays with the rest of the content.
2. **Images.** When the layout has an `images` region, the pictures that
   stand on a paragraph of their own are taken out of the content and go
   there, up to `max-images` of the layout (1 when it has none): the first
   ones on the slide. The others, and all of them when there is no `images`
   region, stay where they are in the text.
3. **Parts.** The rest is divided into parts at the `***` breaks. When the
   layout has part regions up to `part N`, part N gets all parts from N on
   (so no content is lost when a slide has more parts than the layout has
   columns).
4. **Body.** The `body` region gets all parts together, without the breaks.

A region whose content is empty for a slide is not drawn at all, not even
its background. A slide without a heading has no title region; a title
slide without author and date has no `.info`. Regions without content
(shapes) are always drawn.

Several regions may show the same content. A layout should show each piece
of content once, normally either `body` or `part` regions; a layout with
neither gives a warning when a slide has content for them.

## Templates

A region with a quoted string as its content shows that text, with
placeholders in braces filled in:

```css
.footer { content: "{footer}"; }
.page   { content: "{page} / {pages}"; }
.info   { content: "{author}\A{date}"; }
.event  { content: "{event}, {date}"; }
```

| Placeholder     | Is                                                                                  |
| --------------- | ----------------------------------------------------------------------------------- |
| `{key}`         | the value of `key` in the front matter (any key; not case-sensitive)                |
| `{page}`        | the number of the slide, from 1                                                     |
| `{pages}`       | the number of slides                                                                |
| `{layout}`      | the name of the slide's layout                                                      |
| `{slide-title}` | the text of the slide's title, when the layout has a title region                   |

- `\A` (the CSS escape for a line break) or `\n` starts a new line.
- When **all** placeholders of a template are empty, the region is not
  shown. So `"{footer}"` is gone in a deck without `footer:`, and
  `"{author}\A{date}"` shows whichever of the two the deck has. A template
  without placeholders is always shown.
- An unknown key is empty: a typo shows as a missing value, not as
  `{typo}`.
- The text is plain: Markdown in a front matter value is shown as it is.
- The text is a paragraph, styled by the `p` rules of the region: give the
  region its `font-size` and `color`, and keep `p` rules free of absolute
  font sizes, or add a `.footer p` rule (see
  [How styles combine](#how-styles-combine)).

## Layouts: `@layout`

A layout is a named set of regions and rules. Every slide is drawn with one
layout: the one it names, or one chosen from its content (see
[Layouts](decks.md#layouts)).

```css
@layout two-content extends title-and-content {
  .body  { display: none; }
  .left  { content: part 1; left: 64px;  top: 176px; width: 556px; height: 476px; }
  .right { content: part 2; left: 660px; top: 176px; width: 556px; height: 476px; }
  .left h3, .right h3 { color: var(--accent); }
}
```

Inside `@layout name { ... }` go:

- **declarations**, which apply to the slide in this layout, as if in
  `@slide`: a background, text defaults, and custom properties;
- **regions**, which exist only in this layout;
- **element rules** and **region element rules**, which apply only in this
  layout;
- **styles**, each a `@style`: see [Styles](#styles-style).

```css
@layout title-slide {
  background: var(--title-background);   /* the slide, in this layout */
  color: var(--title-text);
  --accent: white;                        /* a custom property, in this layout */
  .footer { display: none; }              /* hide a region of every slide */
  .title { content: title; left: 96px; top: 150px; width: 1088px; height: 250px; vertical-align: bottom; }
  h1 { font-size: 72px; }                 /* an element, in this layout */
}
```

### Regions outside and inside layouts

Regions and rules outside any `@layout` are part of every layout: they are
for what is on every slide, such as the footer and the page number. A
layout can change them (by adding declarations, as in
[Defining a region in parts](#defining-a-region-in-parts)) or remove them
with `display: none`. A region removed in a layout can be brought back in a
layout that extends it, with `display: block`.

### `extends`

`@layout name extends other` starts from everything in `other`: its
declarations, regions and rules, and those of the layout it extends in
turn. Then the layout's own come on top, merged per region and per
property.

```css
@layout photo-left extends title-and-content {
  .body { left: 596px; width: 620px; }    /* the title region stays as it is */
  .images { content: images; left: 64px; top: 176px; width: 492px; height: 476px; }
}
```

- A layout can extend a layout defined later in the file, or in an imported
  theme.
- A chain of `extends` is followed to its start; a loop is cut where it
  repeats.
- Extending a layout that does not exist extends nothing, and gives a warning.
- The styles of the other layout come along, `for` and `group` do not.

### Names

Layout names are made of letters, digits, `-` and `_`, and are not
case-sensitive. Name a layout for what the slide *is*: `agenda`, `team`,
`big-number`, `code`, not for what it looks like. Then decks keep making
sense with other themes.

The app shows the name as words: `big-number` is "Big number" in the Layout
menu.

### Which slides get a layout

The theme decides which layout a slide gets when it names none. A layout
says what slides it is `for`:

```css
@layout cover extends title-slide { for: first; }
@layout four { for: parts-4; }
@layout statement { for: quote, heading; }
```

| `for`           | The slides                                                      |
| --------------- | --------------------------------------------------------------- |
| `first`         | the first slide of the deck                                     |
| `heading`       | only a heading                                                  |
| `parts-3`       | three parts, or any other number                                |
| `parts`         | two or more parts, when no layout is for that number            |
| `images`        | only pictures, and perhaps a heading                            |
| `images-and-text` | pictures and other content                                    |
| `quote`         | only a quote, and perhaps a heading                             |
| `any`           | everything that no other layout is for                          |

- A slide is of the first kind in this table that fits it.
- When two layouts are for the same slides, the last one in the theme wins.
  So a theme that imports another can take over its slides, as `cover` does
  above.
- Every theme needs a layout for `any`. Without one the first layout of the
  theme is used, with a warning.
- `for` and `group` are not inherited with `extends`.
- There are no other rules: a theme without `for` gives every slide the same
  layout, and a theme that imports `default` gets the choices of `default`.

### Defining a layout in parts

A second `@layout` with the same name adds to the first, as for regions.
This is how a theme that imports another changes one of its layouts:

```css
@import "default";
@layout title-slide {
  .title h1 { font-size: 88px; }
}
```

## Styles: `@style`

A layout can have variants that a slide picks by name, such as
[`style: width-33`](decks.md#styles-of-a-layout). Each is a `@style` in the
layout, with only what is different:

```css
@layout photo extends title-and-content {
  .images { content: images; left: 0; top: 0; width: 640px; height: 720px; }
  .body { left: 704px; width: 512px; }

  @style width-33 {
    .images { width: 424px; }
    .body { left: 488px; width: 728px; }
  }
  @style dark {
    background: #000000;                  /* the slide itself */
    p, .title h2 { color: #ffffff; }
  }
  @style width-50 { }                     /* as it is without a style */
}
```

- The app offers the styles of the slide's layout, in the order of the theme,
  in the Style property.
- An empty style, such as `width-50` above, changes nothing. It is for a deck
  that wants to say what it needs, also when a later version of the theme
  has another width by default.
- Names start with a letter and have letters, digits, `-` and `_`. They have
  nothing to do with the names of regions.
- A style can have everything a layout has, but not `for`, `group` and
  styles of its own. It comes on top of the layout, see
  [Which rule wins](#which-rule-wins).
- A slide can have more styles (`style: width-33 dark`). For what both set,
  the one later in the theme wins, in whatever order the slide has them.
- A layout that extends another also has its styles, and can add to them with
  a `@style` of the same name.
- To add a style to a layout of a theme you import, write the `@layout` again
  with only the `@style` in it, see
  [Defining a layout in parts](#defining-a-layout-in-parts).
- `@style` is only possible in a `@layout`: a style is always one of a
  layout. A slide that names a style its layout does not have gets the layout
  without it, and a warning.

Make a style for a variant of the same kind of slide: another width, a dark
version. For another kind of slide, make a layout.

## Elements

Element rules style the content of the slide. The elements are those of the
Markdown (see [Markdown on a slide](decks.md#markdown-on-a-slide)):

| Element      | Is                                                          |
| ------------ | ----------------------------------------------------------- |
| `h1` to `h6` | headings                                                    |
| `p`          | paragraphs, also the text of list items and templates       |
| `ul`, `ol`   | bullet and numbered lists                                   |
| `li`         | list items                                                  |
| `li::marker` | the bullet, number or checkbox of a list item               |
| `blockquote` | quotes                                                      |
| `pre`        | code blocks                                                 |
| `code`       | code in text                                                |
| `strong`     | `**strong**` text                                           |
| `em`         | `*emphasised*` text                                         |
| `del`        | `~~struck~~` text                                           |
| `a`          | links                                                       |
| `table`      | tables                                                      |
| `th`, `td`   | header cells and other cells of tables                      |
| `img`        | pictures in the text (not those in an `images` region), also by [height and place](#img) |

An element rule applies everywhere; with a region in front of it, it applies
only in that region:

```css
h1 { font-size: 56px; }            /* every h1 */
.title h1 { margin-bottom: 0; }    /* an h1 in the title region */
.left p, .right p { font-size: 26px; }
```

Elements are nested as they are in the Markdown: the paragraph of a list
item is a `p` in an `li` in a `ul`, and gets the text properties of all
three (see [Inheritance](#inheritance)). But selectors cannot express
nesting: `li p` or `blockquote p` do not exist. A `p` rule applies to the
paragraphs in lists and quotes too.

## How styles combine

### Which rule wins

For an element in a region, deck4win collects the declarations in this
order; for each property the last one wins:

1. element rules without a region (`h1 { }`): first those outside layouts,
   then those of the layouts the layout extends, then the layout's own, then
   those of the slide's [styles](#styles-style);
2. element rules for the region (`.title h1 { }`), in the same order.

So a rule with a region always wins over one without, also when it is
outside the layout:

```css
.title h1 { color: navy; }
@layout title-slide {
  h1 { color: white; }        /* loses: .title h1 is more specific */
  .title h1 { color: white; } /* wins */
}
```

Within each group, the later rule wins, as in CSS. An `@import` puts the
imported rules where the `@import` is, so rules after it override them.

### Inheritance

Text properties (font, size, colour, alignment, ...) are inherited, from
outer to inner:

1. deck4win's defaults (28px sans-serif, black, line height 1.3, left);
2. `@slide`, then the declarations of the layout (and the layouts it
   extends), then those of the slide's styles;
3. the region;
4. the element and the elements around it: `ul` then `li` then `p` for the
   text of a list item, `blockquote` then `p` for a quote, `table` then
   `th` or `td` for a cell;
5. the inline element: `strong`, `em`, `del`, `code`, `a`.

Box properties (margins, padding, backgrounds, borders) are not
inherited: they apply to the element of the rule.

Relative sizes are relative to what is inherited: `font-size: 0.8em` in
`li` is 80% of the font size of the list; in a region, `em` is the font
size of the slide. This matters for templates and small regions:

```css
@slide { font-size: 30px; }
p { font-size: 30px; }                       /* the footer text will be 30px */
.footer { content: "{footer}"; font-size: 18px; }

p { font-size: 1em; }                        /* better: the footer text is 18px */
```

## Text properties

These properties can be used in `@slide`, in a `@layout`, on regions and on
all elements, and are inherited.

| Property          | Values                                                                 | Notes                                                                                      |
| ----------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `font-family`     | a list of families, in quotes when they contain spaces                 | the first that is installed is used; see [Fonts](#fonts)                                   |
| `font-size`       | a length; `em` and `%` are of the inherited size                       |                                                                                            |
| `font-weight`     | `normal`, `bold`, `lighter`, `bolder`, 100 to 900                      | only regular and bold: 600 and up is bold                                                  |
| `font-style`      | `normal`, `italic`, `oblique`                                          |                                                                                            |
| `font`            | `[italic] [bold] size[/line-height] family`                            | the CSS shorthand; size and family are required                                            |
| `color`           | a colour                                                               | the colour of text, also of underlines and strikethrough                                   |
| `line-height`     | a number (times the font size), or a length                            | `normal` is not supported; use a number such as 1.3                                        |
| `text-align`      | `left`, `center`, `right`, `start`, `end`, `justify`                   | `justify` is `left`: text is never justified                                               |
| `text-transform`  | `none`, `uppercase`, `lowercase`, `capitalize`                         |                                                                                            |
| `text-decoration` | `none`, `underline`, `line-through`, or both                           |                                                                                            |
| `letter-spacing`  | a length, or `normal`                                                  | added after every character                                                                |

`text-align` also positions tables (a centered region centers its tables),
rows of pictures, and a picture that is narrower than its region.

## Box properties

These properties apply to block elements (headings, paragraphs, quotes,
code blocks, tables and their cells, pictures, list items), and are not
inherited. Lengths in `em` are of the element's own font size; `%` of the
width of the region.

| Property                 | Values                          | Notes                                                                   |
| ------------------------ | ------------------------------- | ----------------------------------------------------------------------- |
| `margin-top`             | a length                        | space above                                                             |
| `margin-bottom`          | a length                        | space below                                                             |
| `margin`                 | 1 to 4 lengths                  | only the top and bottom are used                                        |
| `padding`                | 1 to 4 lengths                  | as in CSS: top, right, bottom, left                                     |
| `padding-top` ... `padding-left` | a length                |                                                                         |
| `background`, `background-color` | a colour                | a box behind the element, including its padding                         |
| `border-radius`          | a length                        | rounds the corners of the background                                    |
| `border-left`            | `width [style] colour`          | a bar on the left, inside the box (as for quotes); the colour is required, the style is ignored |
| `border-bottom`          | `width [style] colour`          | a line below the box (as under table headers); the colour is required   |
| `border-left-color`, `border-bottom-color` | a colour      |                                                                         |

There is no `border-top`, `border-right` or `border` on all sides, no
`margin-left` or `margin-right`, and no `width` or `height` (except
`width: 100%` on tables). Elements are always as wide as their region.

### Margins

Margins are vertical only, and work as in CSS:

- Between two blocks, the space is the **larger** of the bottom margin of
  the first and the top margin of the second (margins collapse).
- The top margin of the first block and the bottom margin of the last block
  in a region are left out, so content starts and ends at the region's edge
  (plus its padding).
- The same holds for the blocks inside a quote and inside a list item.
- The paragraphs of a tight list (without blank lines between its items)
  have no margins; the space between its items is that of `li`.

## Element reference

What each element supports, beyond the [text properties](#text-properties):

### `h1` to `h6`, `p`

All [box properties](#box-properties). The built-in themes give headings
`margin-bottom: 0.4em` and paragraphs `margin-bottom: 0.6em`.

### `ul`, `ol`, `li`, `li::marker`

| Rule         | Supports                                                                                                     |
| ------------ | ------------------------------------------------------------------------------------------------------------ |
| `ul`, `ol`   | `margin-top`, `margin-bottom`; `padding-left` is the indent of the items (default `1.3em`); `list-style-type` |
| `li`         | `margin-top` and `margin-bottom` between items; text properties for the item                                 |
| `li::marker` | text properties of the bullet, number or checkbox: `color`, `font-size`, `font-family`, `font-weight`        |

- `list-style-type` (or `list-style`) on `ul` sets the bullet: `disc` (•),
  `circle` (◦), `square` (▪), `none`, or any text in quotes such as
  `"→"` or `"—"`. Without it, bullets change with the nesting level: •, –,
  ◦. Numbered lists always show `1.`, `2.`, ...; task lists ☐ and ☑.
- The marker is placed left of the text, 0.4em away, in the indent. With a
  small `padding-left`, a wide marker (like `10.`) can stick out on the left.
- Lists have no background or border.

```css
ul { padding-left: 1.2em; list-style-type: "→"; }
li { margin-bottom: 0.3em; }
li::marker { color: var(--accent); font-weight: bold; }
ol li::marker { }   /* not possible: no nesting in selectors */
```

### `blockquote`

All box properties; the blocks inside it inherit its text properties. A
`border-left` with `padding-left` makes the usual bar:

```css
blockquote { color: #59636e; font-style: italic; border-left: 6px solid var(--accent); padding: 4px 0 4px 28px; }
```

### `pre` and `code`

- `pre` is a code block. It supports all box properties. Its font family is
  `monospace` unless the rule sets one. Code is never wrapped: when a line
  is wider than the region, the block is set smaller, down to half its size.
- `code` is code within text. Its font family is `monospace` unless the rule
  sets one; its `background` is a colour behind the text (without padding or
  rounded corners).
- `code` rules do not apply to code blocks, and `pre` rules do not apply to
  code in text.

```css
pre  { font-family: var(--mono); font-size: 22px; background: #f2f4f6; padding: 18px 24px; border-radius: 8px; }
code { font-family: var(--mono); background: #f2f4f6; }
```

### `strong`, `em`, `del`, `a`

Text properties only. `strong` is bold, `em` italic and `del` struck through
by themselves; a rule can add to that (`strong { color: var(--accent); }`)
or undo it (`em { font-style: normal; color: red; }`).

Links are underlined when the theme has no `a` rule for the region. With an
`a` rule, they look as it says: add `text-decoration: underline` to keep the
line. Links are clickable in the PDF.

### `table`, `th`, `td`

| Rule        | Supports                                                                                     |
| ----------- | -------------------------------------------------------------------------------------------- |
| `table`     | box properties; text properties for all cells; `width: 100%` to stretch it over the region   |
| `th`, `td`  | text properties; `padding`, `background`, `border-bottom`                                    |

- `th` is bold unless the rule sets a `font-weight`.
- The alignment of a column in the Markdown (`:---:`) wins over
  `text-align`.
- `text-align` on the table (or inherited from the region) also positions a
  table narrower than the region.
- There are no vertical lines between cells.

```css
table { font-size: 24px; }
th { background: #f2f4f6; padding: 10px 18px; border-bottom: 2px solid var(--accent); }
td { padding: 10px 18px; border-bottom: 1px solid #d0d7de; }
```

### `img`

Pictures in the text, in a line or on a paragraph of their own. Supports
`vertical-align` (`top`, `middle`, `bottom` or `baseline`; the default is
`bottom`). For pictures on a paragraph of their own also `margin-top` and
`margin-bottom`, and `text-align` for the row of pictures.

Every picture has two classes, from the [height and the place](decks.md#pictures)
that the deck gives it:

| Class                                             | For                                     |
| ------------------------------------------------- | --------------------------------------- |
| `height-2-lines`                                  | a picture without a height, or 2 lines  |
| `height-1-line`, `height-2-5-lines` and so on     | 1 line, 2.5 lines                       |
| `align-bottom`                                    | a picture without a place in the line   |
| `align-top`, `align-middle`                       | `top` and `middle`                      |

Without a rule for its class a picture has the height and the place that the
class says. A rule can change that, with `height` (a length, not a
percentage) and `vertical-align`:

```css
.height-1-line { height: 1em; vertical-align: middle; }   /* icons */
img.height-5-lines { height: 240px; margin-bottom: 1em; }
.left .align-top { vertical-align: baseline; }
```

`.height-1-line` is short for `img.height-1-line`. Rules for a class win from
those for `img`, and those for `align-` from those for `height-`. A `height`
in a rule for `img` itself has no effect.

## Backgrounds

The slide (in `@slide`, a `@layout` or a `@style`) and regions can have a background:

```css
@slide { background: #faf7f2; }
@layout title-slide { background: #0b2a40 url(title.jpg); background-size: cover; }
.band { left: 0; top: 0; width: 16px; height: 100%; background: var(--accent); }
.card { left: 64px; top: 176px; width: 540px; height: 300px; background: rgba(0, 0, 0, 0.06); border-radius: 12px; }
```

| Property           | Values                                                                    |
| ------------------ | ------------------------------------------------------------------------- |
| `background`       | a colour, a `url(...)`, or a colour and a `url(...)`                      |
| `background-color` | a colour                                                                  |
| `background-image` | `url(...)`                                                                |
| `background-size`  | `cover` (default: fills the box, cut off), `contain` (all of it, centered), `fill` (stretched) |

The colour is drawn first, the picture on top of it, centered. Pictures in
backgrounds are relative to the theme file. `border-radius` rounds the
colour, not the picture. There are no gradients.

A background for one kind of slide goes in a layout, and a variant of it in a
[style](#styles-style). A deck can give a slide a picture of its own with
`background:` in its [meta](decks.md#slide-meta); it covers the background
of the theme.

## Pictures

There are three kinds of pictures:

1. **A region with `content: images`** gets the pictures of the slide
   (those on a paragraph of their own), taken out of the text. They are
   placed side by side, each in an equal share of the region's width,
   `gap` apart. `object-fit` says how each fills its share: `contain`
   (default: all of the picture, as large as fits), `cover` (fills the share,
   cut off at the edges), `fill` (stretched). With one picture and
   `contain`, `text-align` puts it left, centered or right.
2. **Pictures in the text**: all others. They are a number of lines of text
   high, two when the deck does not say, and never wider than the region.
   They are styled with [`img`](#img).
3. **A region with `content: url(file)`**: a picture of the theme, such as
   a logo, placed with `object-fit` and `text-align` as above.

Pictures can be PNG, JPEG, GIF and SVG. A picture that cannot be read shows
as a grey box with its alt text, and a warning.

```css
@layout image {
  .images { content: images; left: 0; top: 0; width: 100%; height: 100%; object-fit: cover; gap: 0; }
  .title  { content: title; left: 0; bottom: 0; width: 100%; height: 136px; padding: 24px 64px;
            vertical-align: middle; background: rgba(0, 0, 0, 0.55); }
  .title h1, .title h2 { color: white; }
}
```

## Fitting content

Regions have a fixed size, and slides have different amounts of content.
When the content does not fit in its region, deck4win makes it smaller until
it does:

- Absolute sizes (`px`, `pt`, `rem`, `vw`, `vh`) in the content's styles are
  multiplied by a factor below 1: font sizes, margins, padding, borders and
  the gaps between pictures. Sizes in `em` and `%` follow what they are
  relative to. So the slide keeps its proportions, only smaller.
- The factor is the largest that fits, down to 0.3. Content that does not
  fit at 0.3 runs past the bottom of the region, with a warning.
- Each region is fitted on its own: the title can stay large while the body
  gets smaller.
- The position and size of the region itself, and its padding, do not
  change.
- `fit: none` on a region turns this off: the content keeps its size, and a
  warning says when it does not fit.

Separately, code blocks are made smaller (to half) when a line is too wide,
and tables wrap their cells when they are too wide.

## Values

### Lengths

| Unit       | Is                                                                                         |
| ---------- | ------------------------------------------------------------------------------------------ |
| `px`       | the unit of the slide: a 1280px wide slide is 1280px wide                                  |
| a number   | px (`left: 64` is `64px`)                                                                  |
| `pt`       | 4/3 px                                                                                     |
| `em`       | the font size: of the element itself for box properties, of the parent for `font-size`, of the slide for the position and size of regions, of the region for its padding |
| `rem`      | the font size of the slide (`@slide`, or the layout's)                                     |
| `%`        | of the slide's width or height for region positions; of the inherited size for `font-size`; of the region's width for padding and margins |
| `vw`, `vh` | 1% of the slide's width or height                                                          |

There is no `calc()`.

### Colours

| Form                              | Example                                   |
| --------------------------------- | ----------------------------------------- |
| `#rgb`, `#rgba`                   | `#0af`, `#0af8`                           |
| `#rrggbb`, `#rrggbbaa`            | `#0f6cbd`, `#0f6cbd80`                    |
| `rgb()`, `rgba()`                 | `rgb(15, 108, 189)`, `rgba(0, 0, 0, 0.55)`, `rgb(0 0 0 / 55%)` |
| a CSS colour name                 | `white`, `navy`, `rebeccapurple`          |
| `transparent`                     |                                           |

There is no `hsl()` and no `currentColor`. Colours with transparency blend
with what is under them.

### Strings and URLs

- Strings are in `"double"` or `'single'` quotes.
- `url(file.png)`, `url("file.png")` and `url('file.png')` are the same.
  Paths are relative to the CSS file that has them (also in an imported
  theme), and use `/` or `\`.

## Fonts

`font-family` is a list; the first family that is available is used:

```css
@slide { font-family: "Brand Sans", "Segoe UI", Arial, sans-serif; }
```

Available are:

- the fonts installed on the computer (Windows installs fonts for all users
  in `C:\Windows\Fonts`, and for one user in
  `%LOCALAPPDATA%\Microsoft\Windows\Fonts`);
- the fonts of the theme, from `@font-face`;
- the generic families `sans-serif`, `serif`, `monospace`, `system-ui` and
  `ui-monospace`, which are always available.

For common fonts that are missing, a similar font is used: Carlito for
Calibri, Liberation Sans for Arial, and so on. This mostly matters when
rendering with `deck4win-cli` on Linux. Characters a font lacks, like
symbols and emoji, come from another font that has them.

Only two weights exist: regular and bold (`font-weight` 600 and up). A
family without a bold or italic font gets a bold or slanted version made
from its regular one.

### `@font-face`

A theme can bring its own fonts:

```css
@font-face { font-family: "Brand Sans"; src: url(fonts/BrandSans-Regular.ttf); }
@font-face { font-family: "Brand Sans"; src: url(fonts/BrandSans-Bold.ttf); }
@font-face { font-family: "Brand Sans"; src: url(fonts/BrandSans-Italic.ttf); }
@slide { font-family: "Brand Sans", sans-serif; }
```

- One `@font-face` per file. Whether a file is bold or italic is read from
  the file itself; `font-weight` and `font-style` in `@font-face` are not
  needed.
- The files must be TrueType fonts (`.ttf`, or a `.ttc` collection).
  OpenType fonts with PostScript outlines (most `.otf` files) cannot be
  used, because they cannot be embedded in the PDF: convert them to TrueType.
- `src` takes one `url()`; `format()` and lists of sources are not
  supported.
- The fonts are embedded in exported PDFs (only the characters that are
  used), so the PDF looks the same everywhere. Check that the licence of a
  font allows embedding.

## Building on a theme: `@import`

```css
@import "default";            /* a theme by name */
@import "brand-base.css";     /* a file, relative to this theme */
@import url(../shared/base.css);
```

- `@import` reads another theme in place, as if its text stood there. Rules
  after the `@import` override it; put it at the top.
- A name is looked up as for `theme:` (next to this theme, its `themes`
  folder, the user's themes folder, then the built-in themes). A theme can
  import the built-in theme of its own name: a `default.css` next to a deck
  that starts with `@import "default";` builds on the built-in default
  theme, not on itself.
- A theme is read once, even when it is imported several times; loops are
  cut.

## The built-in themes

| Theme     | Look                                                                             |
| --------- | -------------------------------------------------------------------------------- |
| `default` | white, blue accent, Segoe UI; the title slide in the accent colour               |
| `dark`    | the default theme in dark colours, light blue accent                             |
| `paper`   | warm off-white, Georgia, a rust accent and a coloured band on the left           |

`dark` and `paper` are made of `@import "default";` and new values for its
custom properties, plus a few rules. The custom properties of `default`:

| Property             | Default                                            | Used for                                          |
| -------------------- | -------------------------------------------------- | ------------------------------------------------- |
| `--accent`           | `#0f6cbd`                                          | headings, bullets, links, rules, table lines      |
| `--text`             | `#1f2328`                                          | text                                              |
| `--muted`            | `#59636e`                                          | quotes, the footer and page number                |
| `--background`       | `#ffffff`                                          | the slide                                         |
| `--surface`          | `#f2f4f6`                                          | code blocks, inline code, table headers           |
| `--line`             | `#d0d7de`                                          | lines between table rows                          |
| `--title-background` | `#0f6cbd`                                          | the title slide                                   |
| `--title-text`       | `#ffffff`                                          | text on the title slide                           |
| `--font`             | `"Segoe UI", "Helvetica Neue", Arial, sans-serif`  | text                                              |
| `--heading-font`     | `var(--font)`                                      | headings                                          |
| `--mono`             | `"Cascadia Mono", Consolas, "Courier New", monospace` | code                                           |

The regions of `default`: `.footer` and `.page` on every slide, and per
layout:

| Layout        | Regions                                                    |
| ------------- | ---------------------------------------------------------- |
| `title-and-content` | `.title`, `.body`                                          |
| `title-slide` | `.title`, `.rule`, `.body`, `.info` (no footer and page)   |
| `section-header` | `.title`, `.rule`, `.body`                                 |
| `two-content` | `.title`, `.left`, `.right`                                |
| `three-content` | `.title`, `.left`, `.middle`, `.right`                     |
| `image-right` | `.title`, `.body`, `.images` (the right half, `object-fit: cover`) |
| `image-left`  | `.title`, `.body`, `.images` (the left half, `object-fit: cover`)  |
| `image`       | `.images`, `.title`, `.body` (no footer and page)          |
| `quote`       | `.title`, `.body`                                          |
| `blank`       | `.body`                                                    |
| `comparison`  | as `two-content`, with headings in the parts styled            |
| `title-only`  | `.title`                                                   |
| `content-with-caption` | `.title`, `.left` (part 1, the caption), `.right` (part 2) |
| `picture-with-caption` | `.title`, `.body`, `.images` (no footer)          |
| `lead`        | `.body`, centered                                          |

Print the full CSS of a built-in theme with:

```sh
deck4win-cli -print-theme default > default.css
```

It is also in the source: [`internal/theme/builtin`](../internal/theme/builtin).

## A theme from scratch

A complete theme without `@import`, with a layout of its own. It shows a
big number with a caption, for slides like "40% fewer tickets".

```css
/* stark.css: black and yellow, large type. */

@slide {
  --accent: #ffd400;
  --ink: #ffffff;
  width: 1280px;
  height: 720px;
  background: #111111;
  color: var(--ink);
  font-family: "Segoe UI", sans-serif;
  font-size: 34px;
  line-height: 1.3;
}

h1, h2, h3 { font-weight: 700; line-height: 1.1; margin-bottom: 0.3em; }
h1 { font-size: 80px; color: var(--accent); }
h2 { font-size: 52px; }
p, ul, ol { margin-bottom: 0.5em; }
li { margin-bottom: 0.2em; }
li::marker { color: var(--accent); }
strong { color: var(--accent); }
a { color: var(--accent); text-decoration: underline; }
code, pre { font-family: Consolas, monospace; }
pre { font-size: 24px; background: #222; padding: 16px 20px; }
blockquote { border-left: 8px solid var(--accent); padding-left: 32px; }
th, td { padding: 6px 32px 6px 0; }
th { color: var(--accent); }

.page { content: "{page}"; right: 48px; bottom: 24px; width: 100px; height: 40px;
        font-size: 20px; text-align: right; color: #777; }
.page p { font-size: 1em; }

@layout title-and-content {
  for: any;
  .title { content: title; left: 80px; top: 48px; width: 1120px; height: 120px; vertical-align: bottom; }
  .body  { content: body;  left: 80px; top: 200px; width: 1120px; height: 460px; }
}

@layout title-slide extends title-and-content {
  for: first;
  .page  { display: none; }
  .bar   { left: 80px; top: 420px; width: 200px; height: 12px; background: var(--accent); }
  .title { top: 120px; height: 280px; }
  .body  { top: 460px; height: 200px; color: #aaa; }
}

@layout section-header extends title-and-content {
  for: heading;
  .title { top: 0; height: 100%; vertical-align: middle; }
  .title h1, .title h2 { font-size: 96px; color: var(--accent); }
}

@layout two-content extends title-and-content {
  for: parts;
  .body  { display: none; }
  .left  { content: part 1; left: 80px;  top: 200px; width: 530px; height: 460px; }
  .right { content: part 2; left: 670px; top: 200px; width: 530px; height: 460px; }
}

@layout image-right extends title-and-content {
  for: images-and-text;
  .body   { width: 600px; }
  .images { content: images; left: 720px; top: 200px; width: 480px; height: 460px; }

  /* Slides pick it with style: wide. */
  @style wide {
    .body   { width: 420px; }
    .images { left: 540px; width: 660px; }
  }
}

@layout image {
  for: images;
  .images { content: images; left: 0; top: 0; width: 100%; height: 100%; object-fit: cover; }
  .title  { content: title; left: 0; bottom: 0; width: 100%; height: 140px; padding: 24px 80px;
            background: rgba(0, 0, 0, 0.6); vertical-align: middle; }
}

@layout quote extends title-and-content {
  for: quote;
  .body { left: 160px; width: 960px; vertical-align: middle; text-align: center; }
  blockquote { border-left: none; padding: 0; font-size: 48px; }
}

/* Its own layout: slides name it with layout: big-number. */
@layout big-number {
  .title { content: title; left: 80px; top: 120px; width: 1120px; height: 300px; vertical-align: bottom; }
  .title h1, .title h2 { font-size: 200px; color: var(--accent); margin-bottom: 0; }
  .body  { content: body;  left: 80px; top: 440px; width: 1120px; height: 200px; font-size: 40px; }
}
```

A slide that uses it:

```markdown
---
layout: big-number
---

## 40%

fewer support tickets since the new installer
```

## Checking a theme

- **Warnings.** Problems in a theme are shown in the status bar, with the
  file and the line: `stark.css:12: unsupported selector "ul li"`. The
  most common: a missing `;` or `}`, a selector that does not exist, a
  `@font-face` without `src: url(...)`, a picture or font that cannot be
  read, a region with an unknown `content`, a `@style` outside a `@layout`.
- **Live preview.** Keep the theme open in an editor and deck4win next to
  it. The preview reads the theme again when you switch to deck4win, or
  press Ctrl+R.
- **All layouts at once.** Render a deck that uses every layout, such as
  [`examples/demo.md`](../examples/demo.md), to PNG files and look at them
  side by side:

  ```sh
  deck4win-cli -theme stark.css examples/demo.md out/
  ```

- **Unknown properties are silent.** A typo in a property name
  (`colour: red`) gives no warning; it is ignored. When a property seems to
  do nothing, check its spelling and the [reference](#reference).

## Reference

Every property deck4win reads, and where:

| Property                        | `@slide`, `@layout`, `@style` | region | element |
| ------------------------------- | :-----------------: | :----: | :-----: |
| `width`, `height`               | slide size          | size   | `table` (`width: 100%`), classes of `img` (`height`) |
| `left`, `top`, `right`, `bottom`|                     | ✓      |         |
| `content`                       |                     | ✓      |         |
| `display` (`none`)              |                     | ✓      |         |
| `padding`, `padding-*`          |                     | ✓      | ✓       |
| `margin`, `margin-top`, `margin-bottom` |             |        | ✓       |
| `background`, `background-color`| ✓                   | ✓      | ✓ (colour only) |
| `background-image`, `background-size` | ✓             | ✓      |         |
| `for`, `group`                  | `@layout` only      |        |         |
| `max-images`                    | `@layout`, `@style` |        |         |
| `transition`                    | ✓                   |        |         |
| `border-radius`                 |                     | ✓      | ✓       |
| `border-left`, `border-bottom`, `-color` |            |        | ✓       |
| `vertical-align`                |                     | ✓      | `img`   |
| `fit`                           |                     | ✓      |         |
| `object-fit`, `gap`             |                     | ✓      |         |
| `list-style-type`, `list-style` |                     |        | `ul`    |
| `font-family`, `font-size`, `font-weight`, `font-style`, `font` | ✓ | ✓ | ✓ |
| `color`, `line-height`, `text-align`, `text-transform`, `text-decoration`, `letter-spacing` | ✓ | ✓ | ✓ |
| `--*` custom properties         | ✓                   |        |         |

At-rules: `@slide` (or `:root`, `section`), `@layout name [extends other]`,
`@style name` (in a `@layout`), `@import`, `@font-face`. Anything else gives a
warning.
