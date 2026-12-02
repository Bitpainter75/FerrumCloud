---
title: Files
nav: Files
description: Areas, folders, uploading, views, tabs, two panes, the viewer, the image editor, the PDF editor, archives, sharing, permissions, versions, trash and search
---

# Files

Files are the heart of FerrumCloud and the page you land on after signing in. Here your files live in ordinary folders, exactly as they do on disk. Documents and wiki pages are nothing but files in these folders; the **Documents** and **Wikis** views just show them in their own way.

![Files with folder tree, list and details panel](images/files.png)

## Areas

Your files are organized in areas, which you see in the side bar:

- **My files** is your personal area. You can do anything in it, and nobody else sees it unless you share something. Even administrators only see it if you let them.
- **Shared areas** belong to nobody in particular, such as a "Family" area for household paperwork and holiday photos. An administrator decides who may do what in them.
- **Server folders** are existing folders on the server, such as shares of your NAS, that an administrator has added. The files stay where they are.
- Folders that someone else has shared with you show up in the side bar as well.

Below the folders come **My shares** and the **Trash**. Administrators manage areas and backups under **Settings** (see [Administration](13-administration.html#areas-and-access)). Then come **Documents** with inboxes, tags and correspondents and, at the very bottom, **Storage**: how much space is used and how much of it your own files take up.

## Folders and files

Click a folder in the tree or in the list to open it. The breadcrumbs above the list show where you are; click any part to jump there.

### New and uploading

The **New** button on the left of the bar at the top offers:

| Entry | What it does |
|---|---|
| **Upload files** | Picks files from your device |
| **Upload folder** | Uploads a whole folder with its subfolders |
| **New folder** | Creates an empty folder |
| **New Markdown file** | Creates a note and opens it in the editor |
| **New text document** | Creates an empty text document (DOCX) and opens it in the document editor |
| **New spreadsheet** | Creates an empty spreadsheet (XLSX) and opens it in the spreadsheet editor |

The quickest way to upload is to drag files from your file manager into the window. Drop them on a folder and they land in that folder. Progress is shown at the bottom.

### When a name is already taken

If the destination already has a file with the same name, FerrumCloud asks, whether you are uploading, copying or moving. The dialog shows both versions side by side with a preview, size and modification time, with the differences highlighted. You choose:

| Choice | Result |
|---|---|
| **Skip** | This file is left out |
| **Replace** | The existing one goes to the trash and the new one takes its place |
| **Rename** | You give the new file a different name |
| **Keep both** | The new one gets a free name like "Name (2)" |
| **Cancel** | Nothing happens at all |

**Do the same for the next conflicts** applies your choice to all the ones that follow.

### Status display

When something takes a while, a status display appears at the bottom right: while uploading, when copying, moving or deleting many files (also between areas and in the trash) and for everything that happens on a server. It says what is running, for example "Copying 1,234 of 5,000 files", shows a bar, the name of the current file and, when copying, the amount transferred. Anything that finishes quickly does not show up at all.

The display stays put while you keep working in the files area, switch folders or use the two-pane view; the operation keeps running on the server even if you leave the page. The button on the right cancels: FerrumCloud stops after the current file. Whatever is finished stays at its new place; an entry that was being copied or moved is rolled back, so the source stays complete. At the end the display says how much was done, what was skipped and what failed; without errors it disappears after a few seconds, otherwise close it with the cross. Each account can run at most three such operations at once.

### Selecting, context menu and dragging

A click selects a file, a double-click opens it. <kbd>Ctrl</kbd> adds to the selection, <kbd>Shift</kbd> selects up to here, <kbd>Ctrl</kbd>+<kbd>A</kbd> selects everything. The arrow keys move from item to item (in the grid also to the tile above and below), <kbd>Shift</kbd> with an arrow extends the selection, <kbd>Enter</kbd> opens. When you hover over an item a checkbox appears that also selects it; on the phone the checkboxes are always there.

As soon as something is selected, the action bar appears at the top: **Download** (a single file directly, several as a ZIP), **Copy**, **Move**, **Delete**, **Share link** (for exactly one item), **Select all** and **Invert selection**.

A right-click opens the context menu. What's in it depends on the file and your permissions, including: **Open**, **Open in new tab**, **Edit**, **Download**, **Rename**, **Move**, **Copy**, **Share link**, **Permissions**, **Mark as wiki**, **Edit image** (pictures), **Edit pages** (PDF), **Extract here** (archives), **Save as ZIP**, **Create an event for this document**, **Available offline**, **Details** and **Delete**. For music there are also **Play**, **Add to queue**, **Edit tags...** and **Convert...**.

You can also drag items with the mouse: onto a folder in the list, in the tree or in the breadcrumbs. Hold <kbd>Ctrl</kbd> to copy instead of move. When you rename or move something, its permissions, share links, versions and links in wiki pages move along with it.

### View and sorting

On the right of the bar you switch between a **grid** with thumbnails and a compact **list**. Under **Sort** you choose name, modified or size; clicking the same field again reverses the order.

FerrumCloud remembers the view and sorting for every folder separately, on every device. A folder without its own choice inherits it from the nearest parent. The **Sort** menu also has **Use this view for subfolders** and **Reset view to default**.

### Details

The details panel on the right shows the size, modification time, location and your permission for the selected item. For pictures it shows the dimensions and, under **Media info**, what the camera recorded; for folders, the number of items. From here you can also create an event for a file or make it available offline.

### Tabs

From a certain window width there are tabs for open folders above the list, just like in a browser. **+** opens a new tab; clicking a folder while holding <kbd>Ctrl</kbd>, or with the middle mouse button, opens it straight in a new tab, as does **Open in new tab** in the context menu. Up to twelve tabs stay open, even after a reload.

## Two panes

If you like working with two folders side by side, **Two panes** in the bar at the top splits your files into two halves. Each half has its own place, breadcrumbs, view and sorting. The active half has a colored frame; <kbd>Tab</kbd> switches between the halves, and the side bar always navigates the active one. Two panes are not available on the phone.

![Two panes with the key bar at the bottom](images/files-dual.png)

A click puts the cursor on an item. <kbd>Ctrl</kbd> marks single items, <kbd>Shift</kbd> marks a range (also <kbd>Shift</kbd> with the arrow keys, <kbd>Page Up</kbd>, <kbd>Page Down</kbd>, <kbd>Home</kbd>, <kbd>End</kbd>), <kbd>Insert</kbd> marks and moves on one row. Every action works on the marked items, otherwise on the item under the cursor.

| Key | Action |
|---|---|
| <kbd>F2</kbd> | Rename |
| <kbd>F3</kbd> | View |
| <kbd>F4</kbd> | Edit (text files) |
| <kbd>F5</kbd> | Copy to the other half |
| <kbd>F6</kbd> | Move to the other half |
| <kbd>F7</kbd> | New folder |
| <kbd>F8</kbd> or <kbd>Delete</kbd> | Delete |
| <kbd>Enter</kbd> | Open |
| <kbd>Backspace</kbd> | One level up |
| <kbd>Esc</kbd> | Clear marks |

With <kbd>F5</kbd> and <kbd>F6</kbd> FerrumCloud asks briefly first; the folder of the other half is already in the field and can still be changed. The key bar at the bottom shows the same keys to click. Dragging between the halves works too, of course, and files from your file manager land in the half you drop them on.

### Working with a server

Administrators can open a folder on a server in the right half instead of a folder of the storage, for example the files of a website. A small switch at the very left of the header of the right half chooses the source: **Storage** or one of the [connections](13-administration.html#connections), plus the targets of **Transfer to server**. The half then shows the start folder on the server with breadcrumbs from `/`, folders first, with size and modification time. The browser remembers the choice.

![On the right a folder on a web server, on the left the storage](images/files-remote.png)

The usual keys apply: <kbd>F5</kbd> copies into the other half, so from the server into the storage or the other way round, <kbd>F6</kbd> moves (the source only disappears once everything in it has been transferred), <kbd>F7</kbd> creates a folder, <kbd>F2</kbd> renames, <kbd>F8</kbd> deletes, <kbd>Enter</kbd> opens a folder, <kbd>Backspace</kbd> goes up one level. Dragging between the halves always copies; dragging inside the server half onto a folder moves there. If a name is already taken at the target, the [conflict dialog](#when-a-name-is-already-taken) asks as usual.

Transfers, deleting and moving on the server keep running in the background; progress and **Cancel** are in the [status display](#status-display). Cancelling a delete stops after the current file; whatever is already deleted stays deleted.

Good to know:

- On the storage side its permissions apply: you only write into the storage where you have write access, and links (symlinks) in the storage are never transferred.
- There is no trash on the server. Deleting and **Replace** in the conflict dialog remove things there for good; a replaced folder is replaced as a whole. When you replace in the storage, the old version goes to the trash as always.
- Files arrive on the server under a temporary name first and are renamed afterwards, so a cancelled transfer never leaves half a file under the real name.
- The server half has no viewer, thumbnails, search, permissions or shares. To look at a file from the server, copy it into the storage.
- Links on the server show a small chain icon; they are skipped when a folder is copied.

## Viewing files

A double-click opens a file in the viewer. <kbd>Left arrow</kbd> and <kbd>Right arrow</kbd> step to the previous and next file in the folder, <kbd>Esc</kbd> closes the viewer.

![The viewer with a Markdown file and table of contents](images/files-viewer.png)

| Kind | How it is shown |
|---|---|
| Pictures | Large, turned the right way round according to the camera; **Edit image** rotates, crops and resizes. Camera RAW files, HEIC from phones and TIFF are shown through a large preview; downloading always gives you the original |
| PDF | In the browser's own frame; on the phone as page images with **Open in PDF app** |
| Text and Markdown | Nicely set for reading, Markdown with a table of contents on the right |
| Video and audio | With the browser's controls; music plays in FerrumCloud's player |
| E-books | In the built-in reader, see [Books](08-books.html) |
| ZIP and TAR | As a tree of their contents, without extracting them |

### Thumbnails

In the grid, tiles show a thumbnail for:

- Photos and graphics: JPEG, PNG, GIF, WebP, BMP, SVG, TIFF, HEIC, HEIF, AVIF, icons (ICO, CUR)
- Camera RAW files (such as CR2, CR3, NEF, ARW, DNG, RAF, ORF, RW2, PEF, SRW): the picture the camera itself stores in the file
- Videos (such as MP4, MOV, MKV, WebM, AVI, MTS): a still frame from the first tenth
- PDF (first page), e-books (EPUB, CBZ, MOBI, AZW3: the cover) and music with an embedded cover (MP3, FLAC, M4A, Ogg, Opus)
- Office files (ODT, ODS, ODP, ODG, DOCX, XLSX, PPTX), if the program stored a thumbnail when saving

Everything else shows an icon. If no picture can be taken from a file, the icon stays as well.

For Markdown and text, **Reading width** sets the text **Narrow**, **Normal** or **Wide**. Code blocks have a **Copy** button.

### Editing and versions

**Edit** opens text and Markdown files in the editor. Markdown has the views **Write**, **Side by side** and **Preview**, a small toolbar for headings, bold, lists, checklists, links and more, and you can simply paste or drop pictures in. They land in an `assets` folder next to the page. <kbd>Ctrl</kbd>+<kbd>S</kbd> saves.

If someone else saved the file while you were editing it, the editor asks: **Load their version** or **Save mine**.

Before anything is overwritten, FerrumCloud keeps the old state. Open the **Version history** in the editor. It lists every earlier version with time and account and highlights what changed compared to now. **Restore this version** brings an old state back; the current one stays in the history.

![The version history comparing two versions](images/files-versions.png)

> **Tip:** If you save several times within ten minutes, only one version is created. The history stays tidy even if you save often.

## Editing pictures

In the viewer, the **Edit image** button (crop symbol) opens a simple image editor, and so does **Edit image** in the context menu of a picture. It is meant for the usual small touch-ups, not as an image editor with layers and filters. You need write permission in the folder or on the file.

![The image editor while cropping, with frame and aspect ratio](images/image-editor.png)

- **Rotate left** and **Rotate right** by 90 degrees, **Flip horizontally** and **Flip vertically**
- **Crop**: a frame with handles at the corners and edges that you drag and move with mouse or finger. Under **Aspect ratio** you choose **Free**, **Like the image** or a fixed ratio such as 1:1, 4:3, 3:2, 16:9 and their portrait counterparts. Next to it is the size of the crop in pixels. <kbd>Enter</kbd> applies the crop, <kbd>Esc</kbd> discards it.
- **Resize**: width and height, optionally with a fixed aspect ratio, plus suggestions of 25, 50 and 75 percent and long edges of 1024, 1600, 2048 and 3840 pixels. The suggestions only make the image smaller; it only gets bigger than the original when you type the number yourself, and at most twice as big.

The steps can be combined; <kbd>Ctrl</kbd>+<kbd>Z</kbd> and <kbd>Ctrl</kbd>+<kbd>Y</kbd> undo and redo them. Below the preview you see how big the result will be. Nothing is written until **Save**: **As a new file** (such as "Sunset (edited).jpg") or **Replace original (old version goes to the trash)**. When replacing, the file keeps its place, its permissions, shares and tags.

FerrumCloud rotates and flips photos (JPEG) **lossless** where possible, without touching the image quality; the line below the preview tells you whether the result stays **lossless** or **will be re-encoded**. It works losslessly when the image edges fit whole blocks of the file, and for cropping also when the crop starts on these blocks at the left and top: for this, cropping offers the **Lossless** checkbox, which extends the frame a few pixels to the top left. As soon as you resize, the image is re-encoded; you then set the **JPEG quality** (default 90). Camera data and colour profile are kept either way, and the orientation from the camera is applied the way you saw the picture.

PNG and BMP stay in their format, PNG without any loss. FerrumCloud cannot write GIF and WebP; they are saved as PNG under a new name. Animated GIFs cannot be edited.

## Editing PDF files

**Edit pages** in the context menu of a PDF opens the page editor. It shows every page as a tile; **Page size** sets how big they are.

Select one or more pages and use the buttons and menus:

- **Rotate left**, **Rotate right**, **Delete page**, **Duplicate**
- Reorder by dragging or with **Move forward** and **Move back**
- **Insert**: **Pages from file ...** (from another PDF or a picture in your files), **Blank page before**, **Blank page after**
- **Crop** with the mouse, optionally with **Remove white margins**, and for all selected pages at once
- **Split into halves** (left and right, or top and bottom), for scanned double pages for example
- **Arrange**: **Reverse order**, **Swap odd and even** and **Interleave front and back sides**, when you scanned a double-sided stack fronts first and backs afterwards
- **Select**: all, none, odd, even, invert or a **Range ...** like `1-3, 7, 10-`
- **Metadata**: title, author, subject, keywords
- **Export as images**: selected or all pages as PNG or JPEG at 72, 150 or 300 dpi into a folder of your files

<kbd>Ctrl</kbd>+<kbd>Z</kbd> undoes a step, <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> or <kbd>Ctrl</kbd>+<kbd>Y</kbd> redoes it. When you **Save**, choose **As a new file** or **Replace the original (old version goes to the trash)**. Replacing keeps the file in its place, with its permissions and shares.

With several PDF files selected, **Merge** joins them into one; change the order in the dialog by dragging.

## Editing spreadsheets

You can edit spreadsheets in XLSX format (from Excel, LibreOffice and similar programs) right in the browser. Double-clicking the file (a tap on the phone) opens it straight in the spreadsheet editor; **Edit** in the viewer or in the context menu opens the spreadsheet editor on its own page; without write access the entry is called **View in spreadsheet editor** and the spreadsheet opens read only. **New** and **New spreadsheet** create an empty one.

![The spreadsheet editor with a household budget](images/office-sheet.png)

The editor covers everyday needs: values and formulas, number and date formats, fonts, colors, borders, alignment, merged cells, several sheets, frozen rows and columns, column widths and row heights, conditional formatting and names for ranges.

- **Save** or <kbd>Ctrl</kbd>+<kbd>S</kbd> writes the file back to the file store. As long as something is unsaved, **Not saved** appears next to the name, and FerrumCloud asks before you leave the page.
- Before every overwrite FerrumCloud keeps the old state, just like with text files. **Versions** (clock icon) lists the earlier states; **Restore** brings one back, the current one is kept as a version.
- If someone else saved the spreadsheet while you had it open, the editor asks: **Reload** discards your changes, **Save anyway** overwrites the others (they are kept as a version).
- The cross at the top right closes the editor and takes you back to the folder, as in the viewer.

### What the editor does not keep

Some things Excel and other programs write into a file are unknown to the editor: charts, pictures and shapes, comments, table objects, pivot tables, data validation (drop-down lists), filters, sheet protection, macros and a few more. So that nothing gets lost, FerrumCloud checks every file when it opens. If it contains such content, it opens **read only** and a notice says what is in it. **Edit as copy** then unlocks editing; saving creates a new file next to it (such as "Report (Copy).xlsx"), the original stays unchanged.

Smaller things that only affect the look at the edges, such as print settings (paper size, margins, headers and footers), sheet tab colors or mixed formatting within a cell, do not prevent editing. A notice you can expand lists them, and the editor asks once before the first save.

> **Note:** The sheet itself stays light like paper even with the dark appearance: spreadsheets nearly always carry black text as a fixed color. On a phone the editor is fine for viewing and small changes; larger work is easier on a computer. Other formats (XLS, ODS, CSV) are not opened by the editor; you can download them as before.

## Editing text documents

You can edit text documents in DOCX format (from Word, LibreOffice and similar programs) in the browser as well. Double-clicking the file (a tap on the phone) opens it straight in the document editor; **Edit** in the viewer or in the context menu opens the document editor on its own page; without write access the entry is called **View in document editor**. **New** and **New text document** create an empty document; paper size and language follow the language of the interface (English: Letter).

![The document editor with an invitation](images/office-doc.png)

The document appears page by page as in a word processor, with headers and footers. The toolbar above offers font and size, bold, italic, underline and strikethrough, colors, links, pictures, tables, alignment, bullets and numbering, indents, line spacing, styles, format painter and search. Comments and tracked changes from the file appear next to the page and are kept when saving. The editor offers no team features (suggestions, accepting or rejecting changes).

Saving, versions, conflicts and closing work exactly as for spreadsheets (see above). The file is saved as DOCX again.

### What the editor does not keep in text documents

Nearly everything Word writes into a file is kept when saving: styles, lists, tables, pictures, headers and footers with page numbers, footnotes, comments, tracked changes, page setup and sections, table of contents and other fields, text boxes, shapes and charts. A few things the editor cannot write back safely: **endnotes**, **embedded objects** (such as an Excel sheet inside a Word document), embedded HTML or RTF sections, subdocuments, macros and **document protection**. Such files open **read only**; **Edit as copy** saves to a new file next to it, the original stays unchanged.

Small things at the edges, namely the fallback rendering of text boxes and shapes for very old programs, text effects such as outline, shadow or glow and the paragraph formatting around equations, do not prevent editing; the editor lists them and asks once before the first save.

> **Note:** The pages stay white like paper even with the dark appearance, and the fonts of the document stay as they are in the file (if a font is missing on your device, the browser uses a similar one). On a phone the page fits the width; that is enough for reading and small changes, larger work is easier on a computer. Older formats (DOC, ODT, RTF) are not opened by the editor; you can download them as before.

## Archives

You open ZIP and TAR files like any other file: the viewer shows their contents as a tree, and you can look at single files without extracting everything. **Extract here** in the context menu puts the contents into a new folder next to the archive. The other way round, **Save as ZIP** packs your selection into a ZIP file in your files.

FerrumCloud only extracts what is safe: it skips entries with suspicious paths or links and tells you how many there were.

## Sharing

### Share links

**Share link** passes a file or folder on to people without an account. In the dialog you set:

- **Valid for**: a number of days or **No expiry** (if the administrator allows it)
- **Password**: optional, at least four characters
- **Allow download**: without it, people can only view pictures, PDF, videos and text

**Create link and copy** creates the link and copies it straight away. Below, **Existing links** lists every link for this item with its expiry, number of views and when it was last opened; here you change the expiry or withdraw a link with **Revoke link**.

![The dialog for sharing by link](images/files-share.png)

All your links are listed in the side bar under **My shares**. Creating links requires the **Manage permissions** permission on the folder; sharing publicly is more than writing.

### Sharing folders with other accounts

To share a folder with someone who has an account, open **Permissions** in the context menu. Under **Choose a user or group** pick the person or group and give them one of three levels:

| Level | What it allows |
|---|---|
| **Read** | View and download |
| **Read and write** | Also upload, change, rename, delete |
| **Manage permissions** | Also change permissions, share links, mark as wiki or inbox, publish |

Permissions apply to the folder and everything below it. The dialog shows separately what is **Set on this folder** and what is **Inherited from parent folders**. There are only grants, no denials; the highest level wins. Anyone without any permission doesn't see the folder at all.

## The trash

Deleted items go to the **Trash** first. By default they stay there for 30 days, after which FerrumCloud removes them for good. The trash is a page of its own in your files; you open it from the side bar. It shows the trash of the area you were just in; if there are several areas, you switch to another one at the top of the bar.

The list shows each item's name, **Original location**, when and by whom it was deleted and its **Size**. Clicking the location opens the folder. Each row has **Restore** and **Delete forever**. Select several items with the check boxes and the same actions appear at the top for all of them. **Empty trash** asks first and then permanently deletes everything in this area's trash.

![The trash](images/files-trash.png)

If the name is taken at the old location by now, the item comes back as "Name (2)". Restoring brings back everything that belonged to the item: permissions, share links with their old address, versions and document details. A published site only comes back if its address hasn't been taken in the meantime; otherwise FerrumCloud tells you so.

## Searching

The search field at the top of the side bar searches your files as you type. <kbd>/</kbd> jumps into it. It searches names and the text inside files, across every area you can read. Text is read from text files (such as TXT, Markdown, CSV), from PDF files with a text layer and from office documents: Word (DOCX) with headers, footers and footnotes, Excel (XLSX) with cell text and numbers, PowerPoint (PPTX) with slides and notes, OpenDocument text, spreadsheets and presentations (ODT, ODS, ODP) and RTF. Pictures and scans only become searchable once they have gone through a document inbox.

Above the results are chips for the kind: **Images**, **Videos**, **Audio** and **Documents**. A click narrows the search to that kind. Two little shortcuts help with documents:

- `tag:Invoice` finds documents with this tag
- `from:Utility` finds documents from this correspondent

Put names with spaces in quotes, like `from:"City Utility Company"`. Both show up as chips above the results and can be removed with a click.

> **Tip:** FerrumCloud notices changes you make outside of it, directly on the NAS for example. On network drives this can take until the next regular scan, 15 minutes by default.
