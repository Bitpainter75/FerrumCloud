---
title: Bookmarks and watch
nav: Bookmarks and watch
description: Bookmarks with folders and tags, import, syncing with Floccus, the bookmarklet and sharing from your phone; GitHub releases and page comparison
---

# Bookmarks and watch

Two little helpers for everything that happens on the web: **Bookmarks** keeps your favorite pages for every browser and your phone in one place, and **Watch** tells you when a project releases a new version or a web page changes. Both are private; everyone only sees their own entries.

## Bookmarks

![Bookmarks with folder tree, tags and list](images/bookmarks.png)

The side bar shows **All bookmarks**, **No folder**, your **Folders** as a tree and your **Tags**. Click a tag to filter the list. The search field at the top searches titles, addresses, descriptions, notes and tags; <kbd>/</kbd> jumps into it.

### Adding a bookmark

**New** opens the dialog. Enter the **Address**, and FerrumCloud fetches the **Title**, **Description** and icon of the page itself, even from devices in your home network like your NAS or router. You can also give it a **Folder**, **Tags** and a **Note** that only you see, such as why you saved the page.

If you've saved the address before, FerrumCloud asks: **Discard the new one, open the existing** or **Keep both**. **Reload** in the context menu fetches title, description and icon fresh later on; anything you changed yourself stays as it is.

A click selects a bookmark, also on its title. Open it with a double click, <kbd>Enter</kbd> or **Open** in the bar at the top; a middle click opens it in a new tab right away. Select several bookmarks the same way as files to move them together, tag them or delete them. Right-click folders to rename, nest or delete them. On the computer, every row and tile shows small icons for **Open**, **Copy address** and **Edit bookmark** in front of **...**; the name appears as a tooltip. All commands with their labels remain under **...** and in the context menu (on the phone: long press).

### Import and export

The gear of the bookmarks is called **Import, export and more**. **Import**, **From the browser and the phone** and **Sync with browsers (Floccus)** are pages of their own; you reach them through the gear or under **Tools** at the bottom of the sidebar, where the open page is highlighted. **Import** reads the HTML file every browser writes when you export its bookmarks. Folders and tags are kept; without a chosen target everything goes into a new folder "Import" with today's date. **Export (HTML)** writes a file in the same format the other way round.

### Syncing with browsers (Floccus)

With the Floccus extension your bookmarks sync both ways with Firefox, Chrome, Edge and other browsers, and with the Floccus app with your phone too. For this FerrumCloud speaks the language of a Linkwarden server. The whole account is always synced, with all folders and tags.

Under **Tools** (or under the gear), **Sync with browsers (Floccus)** opens a page with a guide in three steps:

![The Sync with browsers page](images/bookmarks-floccus.png)


1. **Install Floccus**, as an extension in your browser or as an app on your phone.
2. **Create an app password**: Floccus never signs in with your normal password. Create a separate app password for each browser; you can do that right on the page.
3. **Enter it in Floccus**: in Floccus choose **Add profile** and **Linkwarden** as the type. Then fill in the fields:

| Field in Floccus | What goes in |
|---|---|
| The URL of your Linkwarden server | The address the page shows (it ends in `/linkwarden`) |
| Username | Your username (only shown in Floccus) |
| Access token | The app password from step 2 |
| Server target | Keep it as it is; another name works too, just not an empty one |

In the browser, choose the folder to sync, such as all bookmarks, save the profile and start the first sync. Floccus merges existing bookmarks on both sides.

> **Tip:** The order of bookmarks isn't synced; every browser keeps its own. And since the app password would otherwise travel unencrypted, FerrumCloud should run over HTTPS for this.

### Bookmarklet and sharing from your phone

It works without an extension too. The entry **From the browser and the phone** under the gear explains both:

- **On the desktop: bookmarklet.** Show the bookmarks bar of your browser and drag the **Keep in FerrumCloud** button from the **From the browser and the phone** page into it. On a page you want to keep, click it, and a small window for saving opens.
- **On the phone: share.** Install FerrumCloud on your home screen (see [On the go](12-mobile.html#installing-as-an-app)). FerrumCloud then appears in the share menu of every app, and a shared page opens the dialog for adding it right away.

## Watch

![Watch with the list and the history of a watch](images/watch.png)

Watch takes the tedious checking off your hands. There are two kinds:

- **GitHub release**: reports new versions of a project and, if you like, loads matching files straight into your files.
- **Page**: compares a web page or a part of it and reports changes.

New releases and changes appear in the bell, as a notification on your phone, as a number on the rail (until you open **Watch**) and in the **Watch** tile of the overview. Unseen ones are at the top of the list and highlighted.

### GitHub releases

**New** and the kind **GitHub release**. Under **Repository** enter `owner/name` or simply the address of the project on GitHub; the **Preview** immediately shows the latest release with its files.

- **Also report pre-releases** includes beta and test versions; it's off by default.
- **Load matching files into my files**: under **Files by pattern** write one pattern per line, such as `*linux-amd64.tar.gz`. `*` stands for any number of characters, `?` for one. The preview shows how many files match. Then choose the target folder, which you must be able to write to, and optionally **One subfolder per version**.
- **Load the latest release right now** fetches the files as soon as you create the watch.

With every new release FerrumCloud lets you know, and the matching files are already in your folder by the time you look.

#### When no file matches any more

If a project renames its files, your patterns suddenly stop matching and nothing would be downloaded without a word. So in this case FerrumCloud reports **No matching files** instead of the new release, with the version and the names of the files that are there, in the bell and as a notification, once per release. In the history the release clearly says **No file matches the patterns, nothing was downloaded.**, and the top of the detail shows a note as long as this applies to the latest release.

- **Adjust patterns** opens the dialog straight away with the preview of the latest release.
- Clicking a file name in the history uses it as a template for a new pattern: the version and version numbers become `*`, so `app-1.4.0-linux-amd64.tar.gz` turns into `app-*-linux-amd64.tar.gz`. In the dialog's preview you can click any file that does not match yet in the same way. Check the pattern and save.

If you have several patterns and only one finds nothing, FerrumCloud downloads the rest as usual; the history then lists that pattern under **No match**. A release without any files doesn't count as this case.

### Comparing pages

For the kind **Page**, enter the **Address**. Under **Part of the page (CSS selector)** you can limit the comparison to part of the page, such as `#version` or `main .price`. That keeps ads and changing bits out of it. Leave it empty to compare the whole page. The **Preview** shows the text FerrumCloud will compare.

A **Keyword** makes it more targeted. Under **When to report** choose **On every change**, **When it appears** or **When it disappears**, for example when an item says "in stock".

Every new version is saved. In an open watch, **Versions** lets you compare any two; what disappeared and what's new is highlighted in color.

Pages that are only built in the browser with JavaScript can't be compared; FerrumCloud only sees what the page's server delivers.

### Interval and managing watches

Under **Check** you decide how often to look, from every 15 minutes to daily; hourly by default. **Check now** looks right away, **Open in browser** shows the watched page or the repository releases in a new tab (also in the list context menu), **Pause** stops a watch without deleting it. On the computer, **Open in browser**, **Check now**, **Edit** and **Pause** or **Resume** are also icons in every row of the list, in front of **...**. **Duplicate** creates a new watch with the same settings, for example for another repository with the same pattern and target folder; you then only change the name and address. The **History** shows every event. Use **Sort** to order the list by last change (the default, unseen first), name, last checked or type; a second click reverses the order.

If a check fails several times in a row, you get a notification, at most once a day. When you delete a watch, files it already loaded stay in your files.
