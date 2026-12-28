---
title: The deck4win showcase
author: Maussoft B.V.
date: December 2026
lang: en
theme: default
transition: fade 0.5s
build: slide
header: deck4win showcase
footer: Every layout, every transition, every build
---
build: no
notes: |
  The title-slide layout: chosen by itself for the first slide.
  Everything in this deck is set in the front matter of the deck or of a
  slide; the look comes from the theme alone.
---

# The deck4win showcase

Every layout, every transition and every build, in one deck

---
transition: zoom
numbering: hide
notes: An agenda. The deck's build is slide, so the items slide in.
---

## Agenda

1. Text, lists and code
2. Columns and comparisons
3. Pictures
4. Quotes and endings

---
layout: section-header
transition: push
build: no
notes: The section-header layout, which a slide with only a heading gets by itself.
---

# Text, lists and code

What a slide can hold

---
notes: |
  The title-and-content layout, with every kind of inline text. Nested points get a
  step of their own; the deck's build slides them in.
---

## Inline text

- **Bold**, *italic*, ~~strikethrough~~ and `code`
- A link to [the deck4win site](https://github.com/maussoft/deck4win)
- Nested points
  - build one at a time
  - each with a step of its own
- A bare link: https://commonmark.org

---
layout: title-and-content
build: fade
notes: |
  title-and-content is the PowerPoint name of default. This slide fades its
  points in instead of sliding them.
---

## Numbered and task lists

1. Numbered lists count by themselves
2. They may start anywhere
3. And they fade in, as this slide says

- [x] Task lists show what is done
- [ ] and what is not

---
build: appear
notes: |
  appear: no animation, each point is simply there at the next click.
---

## Three ways to build

- **appear** puts each point there at the next click
- **fade** fades it in
- **slide** slides it in from the left as it fades in
- **no** shows everything at once

---
build: no
transition: wipe
notes: A code block shrinks when a line does not fit.
---

## Code

```go
// Build is how the points of a slide come in.
type Build int

const (
	BuildNone Build = iota // all at once
	BuildAppear            // one by one
	BuildFade              // fading in
	BuildSlide             // sliding in from the left
)
```

---
build: no
notes: |
  A table is not a list: it is shown at once.
---

## A table

| Build    | Animation              | When to use               |
| -------- | ---------------------- | ------------------------- |
| `no`     | none, all at once      | tables, pictures, endings |
| `appear` | none, one at a time    | quick reveals             |
| `fade`   | opacity                | quiet slides              |
| `slide`  | from the left, fading  | lists that tell a story   |

---
layout: section-header
transition: push
build: no
---

# Columns and comparisons

---
transition: push
notes: |
  Two parts, divided by ***, give the two-content layout by themselves. The left
  column builds first, then the right.
---

## Two columns

The parts of a slide are divided by a line of `***`.

- Left first
- then the rest of the left

***

- Right after that
- and last

---
notes: Three parts give three-content.
---

## Three columns

**Plan**

- Ask users
- Write it down

***

**Build**

- Small steps
- Ship each one

***

**Measure**

- Count tickets
- Ask again

---
layout: comparison
build: fade
---

## Comparison

### Before

- Download a zip
- Unpack it
- Add it to the path

***

### After

- Download the MSI
- Double-click it

---
layout: content-with-caption
notes: Part 1 is the caption on the left, part 2 the content on the right.
---

## Content with caption

The caption explains what is on the right, in a few words.

***

- Each point slides in on its own
- The caption is there from the start
- A slide's build applies to all its lists

---
layout: title-only
transition: wipe
build: no
notes: Only the heading: other content would be left out.
---

## Title only: room for what you say

---
layout: blank
build: no
notes: Blank has no separate title region; all content is in one large region.
---

**Blank** puts all content in one region, without a title.

Use it for a slide that is only a statement, a diagram, or a table.

---
layout: section-header
transition: zoom
build: no
---

# Pictures

---
layout: image-right
notes: The picture covers the right half; the points slide in on the left.
---

## Pictures beside text

- The picture covers the right half
- edge to edge, cut where it does not fit
- The points still build

![A landscape](landscape.jpg)

---
layout: image-left
style: width-33
build: fade
---

## Or on the left

- The same, mirrored, and with `style: width-33` a third of the slide
- with the points fading in

![A chart](chart.svg)

---
layout: picture-with-caption
build: no
---

## Picture with caption

A few words about the picture, beside it.

![A landscape](landscape.jpg)

---
layout: image
build: no
transition: fade 1s
notes: The image layout covers the slide; the heading is on a band at the bottom.
---

## A picture covering the slide

![A landscape](landscape.jpg)

---
background: landscape.jpg
layout: lead
build: no
numbering: skip
notes: |
  A background picture behind a lead slide; numbering: skip leaves the
  slide out of the count.
---

# Backgrounds

Any slide can have a picture behind it

---
layout: section-header
transition: push
build: no
---

# Quotes and endings

---
layout: quote
build: no
transition: fade
---

> Content here, layout in the theme.
>
> -- the idea behind deck4win

---
header: A header of its own
footer: This slide has its own footer
notes: Header and footer can be set per slide, as here.
---

## Header and footer

- The deck sets a header and a footer for every slide
- A slide can set its own, as this one does
- Or none, with an empty value

<!-- HTML comments are speaker notes too, as in Marpit. -->

---
transition: none
build: no
numbering: hide
---

## Transitions in this deck

| Transition | Used on                              |
| ---------- | ------------------------------------ |
| `fade`     | the deck's default, 0.5 seconds      |
| `push`     | the sections and the columns         |
| `wipe`     | code and title only                  |
| `zoom`     | the agenda, pictures, the end        |
| `none`     | this slide                           |

---
layout: lead
transition: zoom 0.8s
build: no
---

# Thank you

Questions?
