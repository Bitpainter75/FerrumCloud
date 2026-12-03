---
title: Mail
description: Setting up mailboxes, reading, writing, drafts, attachments to your files, mail to your inbox, invitations, events from mail and reading offline
---

# Mail

FerrumNix reads and writes mail directly on your mail server, just like a mail program. It doesn't mirror your mailbox but asks the server every time; only the list is cached briefly so it appears quickly. On top of that it does what an ordinary mail program can't: put attachments into your files with one click, send a mail as a PDF to your inbox or turn it into an event.

![Mail with folders, list and an open message](images/mail.png)

## Setting up a mailbox

The first time you open **Mail**, FerrumNix offers **Set up a mailbox**. Later you reach all mailboxes through **Manage mailboxes** at the bottom of the Mail sidebar. It's a page of its own with the same content as **Mailboxes** for fetching mail in the documents view; **Add mailbox** in the bar above adds another one: you set up a mailbox once, and it then serves the mail client and, if you like, automatic fetching into your inbox.

![The Manage mailboxes page in Mail](images/mail-accounts.png)

| Field | Meaning |
|---|---|
| **Name** | What the mailbox is called in FerrumNix, such as "Private mail" |
| **IMAP server**, **Port**, **Encryption** | For reading; usually TLS on port 993 |
| **Username**, **Password** | Your login |
| **Own mail address (optional)** | Sender address when writing |
| **Show in the mail client** | The mailbox appears under Mail |
| **Sending (SMTP)** | **SMTP server**, port, encryption; leaving user and password empty means: same as IMAP |
| **Display name when sending (optional)** | Such as "Anna Smith" |
| **Signature** | As text and, if you like, with formatting |

**Test connection** and **Test SMTP** check both directions. FerrumNix only ever connects encrypted, with TLS or STARTTLS.

Under **Available offline** you also choose which folders this device keeps for reading without a connection, see [Mail offline](#mail-offline).

## Reading

On the left are your mailboxes with their folders, the list is in the middle and the open message on the right. Drag the edge of the list to change its width. New messages show up right away in the list and in the count on the toolbar if the mail server supports it (IMAP IDLE, which most do). Otherwise the list refreshes every minute on its own as long as the page is visible.

Unread messages are in bold. The keyboard gets you through the list quickly:

| Key | Action |
|---|---|
| <kbd>J</kbd> or <kbd>Down arrow</kbd> | Next message |
| <kbd>K</kbd> or <kbd>Up arrow</kbd> | Previous message |
| <kbd>Shift</kbd>+<kbd>Down arrow</kbd> or <kbd>Up arrow</kbd> | Extend the selection without opening |
| <kbd>S</kbd> | Flag or remove flag |
| <kbd>U</kbd> | Read or unread |
| <kbd>Delete</kbd> | Delete |
| <kbd>C</kbd> | New mail |
| <kbd>R</kbd>, <kbd>A</kbd>, <kbd>F</kbd> | Reply, reply all, forward |

Select several messages with the checkboxes, <kbd>Ctrl</kbd> or <kbd>Shift</kbd>. The action bar above the list is always there and works on the selected messages, otherwise on the open one: **Mark as read**, **Mark as unread**, **Flag**, **Move to** and **Delete**. You can also drag messages onto a folder on the left.

**Delete** moves to the trash of your mail server. In **Trash** and **Junk** there is a button at the top, **Empty trash** or **Empty spam**, which deletes every message there for good.

Right-click a folder to create a **New subfolder**, rename it or delete it.

### Shown safely

FerrumNix shows HTML mail in a sealed-off frame where no scripts run. It doesn't load pictures from the web at first, because they tell the sender when you opened the mail. Instead a notice at the top offers **Show images**. **Always show** remembers a sender, or everyone at a domain.

Even then it isn't your browser that loads the pictures but the server, which embeds them in the mail. So the sender only ever sees your server, never your device.

### Searching

When you're in Mail, the search field at the top searches your mail. **Filters** narrow it to **Unread only** or **Flagged only**, and **Search all folders** searches every folder of the mailbox. The search runs on the mail server, so you also find older messages that aren't in the list.

## Writing

**Write** (or <kbd>C</kbd>) opens a new message. **Reply**, **Reply all** and **Forward** are in the open message and in the context menu of the list; **Forward as attachment** sends the whole message along as a file.

![The compose window](images/mail-compose.png)

- **To** takes addresses as chips, and after a click on **Cc, Bcc** so do the fields for copies; separate addresses with a comma, a semicolon or <kbd>Enter</kbd>. As you type, FerrumNix suggests addresses as "Name &lt;address&gt;": from your contacts, from people you wrote to recently and from people who wrote to you. Pick one with the arrow keys and <kbd>Enter</kbd>. Senders such as "noreply" are left out. Pick a group of your contacts and all its members go in.
- Format the text with the small toolbar: **Bold**, **Italic**, **List**, **Link**, **Quote** and **Remove formatting**.
- **Attach** adds files from your device, **From your files** adds files from FerrumNix, **From documents** adds documents from Documents (search by title, several at once; being allowed to read the document is enough). From Documents, **Send by mail** opens a new message with the documents already attached. You can also drop or paste files into the window.
- Your signature is added below the message automatically.

<kbd>Ctrl</kbd>+<kbd>Enter</kbd> sends, <kbd>Ctrl</kbd>+<kbd>S</kbd> saves a draft. After sending, a copy goes to the **Sent** folder.

### Drafts

FerrumNix saves your draft every 30 seconds and when you close the window, on the mail server in the **Drafts** folder. So you'll find it in any other mail program too. A message in the Drafts folder opens straight in the compose window. **Discard** asks first and then also deletes the saved draft.

## Mail and the rest of FerrumNix

### Attachments to your files

Every attachment has **Save to files**, and above them is **Save all attachments to files**. You pick a folder, and if a file with the same name is already there, the familiar conflict dialog from [Files](03-files.html#when-a-name-is-already-taken) helps out.

### Mail to your inbox

**To inbox** puts the message as a PDF with all its attachments into an inbox of the documents view, just like automatic fetching. You choose the **Inbox** and whether the message should then be moved to another folder.

### Contacts

If the sender is already in your contacts, **Open contact** takes you there. Otherwise **Add to contacts** creates them in an address book of your choice.

### Invitations

If a message contains an invitation to an event, a card with **When**, **Where**, **Organizer** and **Attendees** appears above the text. **Accept**, **Maybe** or **Decline** puts the event into a calendar of your choice and sends your answer to the organizer. Replies to your own invitations are applied with **Update the event**, cancellations with **Remove from calendar**.

### Events from mail

**Create event** (the calendar icon in the open message) turns a message into an event. FerrumNix looks for a date and time in the subject and text, such as "December 3, 2026 at 2:30 PM", and for a place in lines like "Location:", and fills in the event. If it finds no date, it suggests tomorrow at 9 and tells you so. The event stays linked to the message.

**Link to event** attaches the message to an existing event. Linked events are listed above the message under **Linked to event**, and in the event, **Open mail** takes you back to the message.

## Mail offline

Unlike elsewhere in FerrumNix, you don't need to mark anything for mail: on every device that can read offline, FerrumNix keeps the chosen folders of each mailbox ready, by default only the inbox. For each folder that is the newest 200 messages with attachments up to 5 MB.

Choose the folders in **Manage mailboxes** under **Available offline**; the choice applies to this device only. Without a connection, Mail shows the stored folders with a quiet notice. Writing, moving, deleting and searching don't work then, and opening a message offline doesn't mark it as read. There's more in the chapter [On the go](12-mobile.html#offline-reading).

## On the phone

On the phone, the list and the message take turns. Write with the round button at the bottom right. Your phone's back button closes an open message or the compose window and returns you to the list of the same folder; anything you started writing is kept as a draft.
