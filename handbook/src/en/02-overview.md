---
title: The overview
nav: The overview
description: Tiles with everything that is waiting for you, search across everything, customizing, columns and the helper tiles
---

# The overview

The overview is where you see what's going on today: letters that arrived in your inbox, your latest mail, the next appointments and birthdays, a new release of a project you follow, and whether last night's backup worked. It's the first icon on the rail.

![The overview with the search field at the top, inboxes, mail, events and backup](images/overview.png)

## The tiles

Each tile sums up one section. Click an entry to open it right where it lives; the small **Open** button at the right of a tile's header takes you to the whole section.

| Tile | What it shows |
|---|---|
| **Inboxes** | New documents per inbox, and the most recent ones with their suggestion |
| **Latest mail** | The eight newest messages from the inboxes of all your mailboxes; unread ones in bold |
| **Events** | Events in the next two weeks and birthdays from your contacts |
| **Watch** | New releases and page changes, unseen ones first, plus watches with errors |
| **Backup** | Administrators only: state of each plan, last and next run, age of the newest archive |
| **Recently changed** | The files and wiki pages you can read that changed most recently |
| **Continue reading** | The book you are reading right now, with your progress |
| **System** | Administrators only: free space, jobs with errors, version |

Tiles for sections your installation doesn't offer don't appear at all. **Reload** at the top right, next to the search field, refreshes every tile.

> **Tip:** The **Backup** tile shows a clear warning as long as no plan backs up FerrumCloud itself. How to fix that is explained under [Backup](12-administration.html#backup).

## Search everywhere

The **Search everywhere** field sits in the top bar of the overview, on a phone in the row right below it. From two characters on, a group with the first five results appears above the tiles for each section: **Files and documents**, **Mail** (all folders of all mailboxes), **Music**, **Books**, **Contacts**, **Bookmarks** and **Watch**. Each group shows up as soon as its section answers; sections without results stay hidden.

![Search across everything with results from several sections](images/overview-search.png)

**Show all** opens that section with the same search term. <kbd>Esc</kbd> clears the search, and <kbd>/</kbd> takes you to the search field from anywhere on the overview.

You only ever find what you are allowed to read. In files FerrumCloud doesn't just search names but also the text inside: Markdown and text files directly, PDF through their text layer or text recognition.

## Customizing

You decide which tiles you see and in which order. Click **Customize** at the top. On the **Customize** page you turn each tile on or off and change the order by dragging with the mouse or with the **Move up** and **Move down** buttons. **Default** brings back the original layout, **Save** keeps yours and takes you back to the overview, **Cancel** discards the changes.

![The Customize page of the overview](images/overview-customize.png)

The layout belongs to your account and applies on every device.

### Columns

Under **Columns** you choose how the tiles are arranged:

- **Automatic** (the default): as many columns as fit the width of the window.
- **1** to **4**: a fixed number of columns. For each tile you then pick its column under **Column of the tile**, and the order applies within each column.

If the window is too narrow for your fixed number, FerrumCloud merges columns rather than cutting tiles off.

## The helper tiles

Four small helpers are turned off by default. Turn them on under **Customize**. Their settings are behind the gear in the tile header.

### Clock and date

Shows the time, weekday, date and calendar week. The gear lets you add a **Second time zone**, for relatives abroad for example, and give it a name of your own.

### Weather

Shows the current weather and a five-day forecast. Use the gear and **Search place** to choose your location. The server asks for the weather, not your browser, and it only passes on the location, rounded to two decimal places. The source of the data is shown in the tile.

### Note

A little note for quick jottings in Markdown, such as a shopping list with `- [ ] buy milk`. Click into it to write; it saves by itself after a short pause and when you leave, or right away with <kbd>Ctrl</kbd>+<kbd>S</kbd>.

The note is an ordinary file in your files, by default `Notizen/Pinnwand.md` in your own area, with versions like any other file. Use the gear to pick another file or create a new one. If someone changed the file elsewhere in the meantime, the note asks whether you want to **Reload** or **Save anyway**.

### Calculator

Works out whatever you type, with brackets, powers and percentages like a desk calculator: `200 + 10 %` gives 220. Both comma and point work as the decimal mark. <kbd>Enter</kbd> or <kbd>=</kbd> calculates, <kbd>Esc</kbd> clears the field. The **History** keeps your last ten calculations in this browser; **Use result** puts an earlier result back in.
