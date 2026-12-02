---
title: On the go: phone, offline and notifications
nav: On the go
description: Installing FerrumCloud as an app, the interface on the phone, reading offline and notifications on your device
---

# On the go: phone, offline and notifications

FerrumCloud is just as much at home on your phone as on your desk. It runs in the browser, but you can put it on your home screen like an app, read selected content without a connection, and get notified when something new arrives.

![FerrumCloud on the phone: the overview](images/phone-overview.png)

## Installing as an app

Open FerrumCloud in your phone's browser and choose **Add to Home screen** or **Install app** in the browser menu. From then on FerrumCloud starts like an app of its own, without an address bar.

This only works when FerrumCloud is reachable over HTTPS. The same goes for reading offline, notifications and sharing pages from other apps to your bookmarks. Over `http://` in your home network everything else works, just not these three.

## The interface on the phone

At the bottom is a bar with **Overview**, **My files**, **Documents**, **Mail** and **More**. **More** opens a drawer with every section as a grid, plus **Account** and **Help**. At the top of the drawer is the search across everything; <kbd>Enter</kbd> searches and closes the drawer.

![Files on the phone](images/phone-files.png)

The header only shows the menu, the section, the bell and your account. Filters, sorting, view and the actions for a selection sit in a row of their own below it that you can swipe sideways. When music is playing, the player bar sits above the bottom bar.

A few things work a little differently on the phone:

- A tap opens a file, a long press brings up the context menu. The checkboxes for selecting are always visible.
- Dialogs slide up from the bottom or fill the whole screen.
- The viewer shows PDF files as page images; **Open in PDF app** hands the file to your PDF app.
- In Mail, the list and the message take turns, and your phone's back button takes you from a message or the compose window back to the list.
- Two panes and tabs in your files are only available on larger screens.

![Mail on the phone](images/phone-mail.png)

## Offline reading

For the train, a plane or a basement without reception, you can make content available offline on a device. Offline you can read it; editing only works with a connection.

### What you make available offline

Only what you choose yourself is stored offline, and you choose it right where it is:

| What | Where |
|---|---|
| File or folder | Context menu or details panel in your files: **Available offline** |
| Wiki | In the wiki view under **More**: **Wiki available offline** |
| Document or saved view | In the documents view, in the **Views** menu or from the selection |
| Book | In the library or the reader: **Make available offline** |
| Album | In an album's header in Music: **Available offline** |
| Bookmarks | Under the gear of the bookmarks: **Bookmarks available offline**, then searchable offline too |

A folder takes at most 1000 files and 1 GB, a view up to 200 documents. FerrumCloud keeps wikis and folders up to date in the background while the device is online; only what has changed is loaded again.

Mail is the exception: you don't need to mark anything for it. How it works is explained under [Mail offline](05-mail.html#mail-offline).

### Your offline content at a glance

In the account menu, open **Available offline**, a page in the **Account** area. It lists everything this device keeps offline, with kind, size and last update, and how much of the browser's storage is in use. **Update now** refreshes an entry, **Remove** deletes it from the device, **Update all** and **Remove all** work on everything.

### Without a connection

When the device can't reach the server, **Offline, read only** appears at the top. You see the stored state; buttons for changing things are grayed out. Reading positions and highlights in books made offline, and counted plays of music, are passed on as soon as the device is back online.

> **Tip:** When you sign out, FerrumCloud deletes all offline content from the device. If there are changes that haven't reached the server yet, such as a reading position, it asks first.

## Notifications on your device

FerrumCloud can send every notice from the bell as a notification to your phone or computer, even while FerrumCloud is closed. The quickest way is the bell itself: as long as the device doesn't get notifications, it shows **Turn on notifications on this device** at the top (**Later** hides this for two weeks). Alternatively open the **Notifications** page from the account menu and click **Turn on**. The browser then asks whether to allow notifications. **Send test** checks that everything arrives. It applies to the device you turn it on for.

You are notified about, among other things:

- new documents in your inboxes
- event reminders, and birthdays the day before
- new releases and changed pages you watch, and releases in which no file matches your patterns
- errors when watching, in text recognition and when mirroring Lyrion favorites
- documents moved after a change to a storage path
- finished or failed music conversions
- errors when fetching mail
- a sign-in with one of your recovery codes
- for administrators: failed backups and the server getting stuck

The same notifications are in the bell at the top right. **Mark all as read** tidies them up. If a notification arrives while FerrumCloud is open, the bell shows it right away. Clicking the notification brings FerrumCloud to the front and opens the right place, such as the inbox or the watch.

On iPhone and iPad you first have to add FerrumCloud to the home screen and open it from there, otherwise the browser can't show notifications. If they are blocked in the browser, the bell says so; allow them via the lock next to the address or the browser's site settings, in the installed app via the device settings. Over `http://` it isn't possible, and the bell points that out. In Brave the notification permission alone is not enough: you also have to turn on "Use Google services for push messaging" at `brave://settings/privacy` (then restart Brave once); otherwise FerrumCloud reports that the browser could not register for notifications.
