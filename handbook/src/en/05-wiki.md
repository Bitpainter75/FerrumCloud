---
title: Wiki and publishing
nav: Wiki and publishing
description: Folders as wikis, the page tree, writing and linking, callouts, broken links and a wiki as a website of its own
---

# Wiki and publishing

Notes become a wiki, and a wiki becomes a website. Any folder of Markdown pages can be a wiki, with a page tree, a table of contents and editing right on the page. Paste a screenshot and it's there. Every saved state is kept. And if you want to show your travel diary or a how-to to others, publish the wiki under an address of your choice.

![The wiki view with page tree, page and table of contents](images/wiki.png)

## Turning a folder into a wiki

A wiki is an ordinary folder in your files. You turn it into a wiki with **Mark as wiki** in the folder's context menu, or, if you are already inside the folder, with a right-click on an empty spot and **Mark this folder as wiki**. This needs the **Manage permissions** permission on the folder.

The wiki then appears on the rail under **Wikis** for everyone who can read the folder. At first its display name is the folder name. **More** and **Display name of the wiki** let you give it a nicer one without renaming the folder.

The pages stay ordinary `.md` files with the permissions of their folder. What you change in your files you see in the wiki and the other way round. **Remove wiki mark** turns the wiki back into a plain folder; the pages stay where they are.

> **Tip:** Wikis created with LeafWiki can simply be added: FerrumCloud reads its file format, order and attachments without rewriting any files.

## How the wiki view is laid out

The wiki view has three columns:

1. **The page tree on the left.** Subfolders are chapters. A file called `index.md` or `README.md` is the page of the chapter itself and isn't listed again as a separate page. **Collapse all** tidies up the tree.
2. **The page in the middle**, set for reading, with breadcrumbs above it. At the bottom are the **Pages linking here**.
3. **The table of contents on the right**, built from the headings of the page, with your current position highlighted. It also lists the **Attached media**. You can collapse it.

Drag the edges of the page tree and the table of contents to change their width.

You decide the order in the tree: drag pages and chapters to where you want them. Without an order of your own they are sorted from A to Z. The order is stored in the folder and applies to the published website too.

<kbd>Ctrl</kbd>+<kbd>Alt</kbd>+<kbd>P</kbd> opens **Go to page**: type a few letters of the title, choose with the arrow keys and jump there with <kbd>Enter</kbd>. **Copy link** puts the address of the current page on the clipboard.

## Creating and writing pages

**New page** and **New chapter** in the page tree create pages. The file name is made from the title. Right-click a page to create a **New subpage**; the page then becomes a chapter. The same menu lets you rename and delete pages and **Show in files**.

To edit, press <kbd>E</kbd> or click **Edit**. The page turns into the editor right where it is, with **Write**, **Side by side** and **Preview** and the same toolbar as in your files. Paste pictures from the clipboard or drop them in; they are saved as files in an `assets` folder next to the page and linked relatively. <kbd>Ctrl</kbd>+<kbd>S</kbd> saves.

![A wiki page in the editor with preview](images/wiki-edit.png)

As soon as you type `[` for a link, the editor suggests matching pages of the wiki. If you later rename or move a page, FerrumCloud updates the links in every page that points to it.

Every saved state stays in the **Version history**, see [Editing and versions](03-files.html#editing-and-versions).

### Callouts

For notes, tips and warnings there are callout boxes. They sit between two lines of three colons:

```
:::tip Good to know
The key hangs next to the door.
:::
```

There are four kinds: `info`, `tip`, `warning` and `danger`. The title after the kind is optional. The boxes look the same in the wiki and on published sites.

### Broken links

Under **More**, **Broken links in the wiki** opens a page of its own next to the page tree: a list of all links whose target doesn't exist, with the page they are on and the **Missing target**. For the current page there is the same check as **Broken links on this page**.

## Publishing a wiki

A few clicks turn a wiki into a website of its own, for a travel diary, a how-to for the family or the documentation of a project. Open the wiki and choose **Publish** under **More**. This needs the **Manage permissions** permission on the folder. The settings are on a page of their own in the middle of the wiki view, the page tree stays on the left; the arrow at the start of the bar at the top (**Back to the page**) returns to the page you came from.

![The Publish page in the wiki view](images/wiki-publish.png)

| Field | Meaning |
|---|---|
| **Name in the address** | The site is then reachable at `/p/<name>`, such as `/p/travel-diary`. Allowed are a to z, 0 to 9 and hyphens |
| **Title** and **Subtitle** | Shown at the top of the website; the title starts out as the name of the wiki |
| **Accent colour**, **Theme**, **Logo** | Light, dark or **Like the reader's device**, plus color and logo |
| **Who may read it** | **Public**, **With password** or **Accounts only** |
| **Custom CSS** | Expandable: your own styles for the website, see below |

**Public** means anyone who knows the address. **With password** asks for a password but no account. **Accounts only** lets in only people signed in to FerrumCloud who may also read the folder there.

![A published wiki in the reading layout](images/site.png)

The published website looks like the reading view of the wiki: page tree on the left in the same order, page in the middle, table of contents on the right, plus a search and **Previous** and **Next** at the end of every page. It reads well on a phone too. Anyone who is signed in and may write also sees **Edit** there, which takes them straight to the same page in FerrumCloud.

Published wikis carry a small globe in the list of wikis. The **More** menu then offers **Open published site**, **Copy public link**, **Edit publication** and **Take offline**. Only the person who published it can change or end the publication.

A few things worth knowing:

- Pages with `draft: true` in their front matter stay unpublished, as do files and folders whose name starts with a dot or an underscore.
- Search engines never index published sites.
- If you delete the folder, the website goes offline immediately. If you restore it from the trash, it comes back as long as its address is still free.
- Each wiki can be published exactly once.

### Custom CSS

If accent colour, theme and logo are not enough, give the website your own styles under **Custom CSS** on the **Publish** page. **Save and preview** saves and opens the website in a new tab.

```css
html.site .site-header {
  background: #1d3557;
}
html.site .md-content h1 {
  color: #e63946;
}
html.site[data-theme] {
  --bg: #0d1b2a;
}
```

Start every selector with `html.site` so your styles win over the built-in ones. With `html.site[data-theme="dark"]` or `html.site[data-theme="light"]` a rule applies only to the dark or light theme. These areas have fixed names:

| Class | Area |
|---|---|
| `.site-header` | Header bar at the top, containing `.site-brand` (logo, title, subtitle) and `.site-search` (search field) |
| `.site-body` | Everything below the header |
| `.site-nav` | Page tree on the left |
| `.site-content` | Middle column, containing `.site-crumbs` (breadcrumbs), `.site-article` or `.md-content` (the page text) and `.site-pager` (Previous and Next) |
| `.site-toc` | Table of contents on the right |

Because strangers read the website, the CSS may not load anything from elsewhere or run anything. FerrumCloud rejects it on saving, with a note, if it contains `@import`, `@font-face`, `image-set()`, the character `<` or a `url()` with an address. `url()` is allowed only with embedded images (`data:image/png`, `jpeg`, `gif` or `webp`, no SVG). Fonts installed on the reader's device are chosen with `font-family`. At most 64 KB.
