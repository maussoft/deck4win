---
title: deck4win
author: Maussoft B.V.
date: December 2026
footer: deck4win, content and layout apart
theme: default
---

# deck4win

Slide decks in Markdown, laid out by a theme

<!-- The first slide gets the title layout by itself. -->

---

## Content here, layout in the theme

- The deck is a Markdown file: **content only**
- The theme is a small CSS file: *all of the look*
- A slide never says how it looks, only what it is
- Change the theme and every slide follows

<!-- A comment that is not a layout directive is a speaker note. -->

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

## Pictures

A picture on a line of its own is content. The theme decides where it goes:
next to the text in the *image-right* layout.

- PNG, JPEG, GIF and SVG
- Pictures on the web are not downloaded

![A bar chart](chart.svg)

---

## The view from here

![Landscape](landscape.jpg)

---

> Separating content from presentation is the whole point.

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

<!-- layout: blank -->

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
