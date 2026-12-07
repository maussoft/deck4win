---
title: deck4win
author: Maussoft B.V.
date: December 2026
footer: deck4win, content and layout apart
theme: default
transition: fade
---
notes: The first slide gets the title layout by itself.
---

# deck4win

Slide decks in Markdown, laid out by a theme

---
notes: |
  A slide starts with its own front matter, like the deck does.
  The list is written with *, so it builds one item at a time.
---

## Content here, layout in the theme

* The deck is a Markdown file: **content only**
* The theme is a small CSS file: *all of the look*
* A slide never says how it looks, only what it is
* Change the theme and every slide follows

---
transition: push
---

# A section

---

## Two parts, two columns

The parts of a slide are divided by `***`. With two parts the slide gets the
*columns* layout.

- Left goes in the first column
- Right in the second

***

```go
func main() {
	fmt.Println("hello, slides")
}
```

> The code shrinks when a line is too long.

---
layout: comparison
build: yes
---

## Comparison

### Before

- Six steps
- Admin rights

***

### After

- Two steps
- Per user

---

## Pictures

A picture on a line of its own is content. The theme decides where it goes:
covering the right half in the *image-right* layout.

- PNG, JPEG, GIF and SVG
- Pictures on the web are not downloaded

![Landscape](landscape.jpg)

---
layout: picture-with-caption
---

## A caption

The picture covers the rest of the slide, cropped to fit.

![Landscape](landscape.jpg)

---
transition: zoom
---

## The view from here

![Landscape](landscape.jpg)

---

> Separating content from presentation is the whole point.

---
layout: lead
---

# Lead

Everything centered, as in Marpit

---

## A table

| Layout      | Chosen when                    | Regions              |
| ----------- | ------------------------------ | -------------------- |
| title       | the first slide                | title, body, info    |
| section     | only a heading                 | title, body          |
| columns     | two parts                      | title, left, right   |
| image-right | pictures and text              | title, body, images  |
| image       | pictures and a heading         | images, title        |
| quote       | only a quote                   | body                 |
| default     | anything else                  | title, body          |

---
layout: blank
---

## A long slide

This slide names its layout, *blank*, which has no title region. When the
content does not fit, the region makes the text smaller until it does.

1. First point with some more words to wrap around the line
2. Second point with **bold**, *italic*, ~~struck~~ and `code`
3. Third point with a [link](https://github.com/maussoft/deck4win)
   - A nested point
   - Another nested point
4. Fourth point
5. Fifth point
6. Sixth point
7. Seventh point

- [x] A task that is done
- [ ] A task that is not
