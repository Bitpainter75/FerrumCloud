---
title: Contacts and calendar
nav: Contacts and calendar
description: Address books and calendars, sharing, birthdays, repeating events, reminders, tasks and syncing with your phone and Thunderbird
---

# Contacts and calendar

Contacts and calendars live in FerrumCloud and sync with your phone, your tablet and Thunderbird. You can share address books and calendars with other accounts, such as a family calendar or an address book of doctors and tradespeople.

## Contacts

![Contacts with list and an open contact](images/contacts.png)

Under **Contacts** the list is on the left, with a letter bar for jumping around quickly, and the selected contact on the right. In the side bar you choose **All contacts**, a single address book or a group. The search field at the top searches names, companies, email addresses and phone numbers.

### Adding a contact

**New contact** opens the editor. A contact can hold as much as on your phone:

- name with **First name**, **Last name** and, under **More name fields**, title, middle name, suffix and nickname
- **Company**, **Department**, **Job title**
- as many phone numbers, email addresses, addresses and websites as you like, each with a **Type** (such as home or work)
- **Birthday** and **Anniversary**, also **without year**
- **Note**, **Groups** (separate several with commas) and a photo

A contact needs at least a name, a company, an email address or a phone number. Fields FerrumCloud doesn't show itself, such as special details from your phone, are left untouched when you save.

If a contact was changed elsewhere in the meantime, on your phone for example, FerrumCloud tells you when you save instead of overwriting the other change.

### Address books

Everyone has their own address book "Kontakte" that can't be deleted. At the bottom of the contacts sidebar (or under **More**), **Address books** opens a page of its own. There **New address book** creates more, rename them, give them a color or share them. When you **Share**, pick accounts and give each **Read** or **Read and write**. A shared address book shows up for the others with "by" and your name.

![The Address books page](images/contacts-books.png)

**More** also has **Import vCard file** and **Export as vCard**. When importing, contacts with the same identifier are updated rather than added twice.

## Calendar

![The calendar in week view](images/calendar.png)

The calendar has the views **Month**, **Week**, **Day**, **Agenda** and **Tasks**. Switch between them under **View**; the browser remembers your choice. **Previous**, **Next** and **Today** move through time. On the phone the calendar starts with the agenda.

The side bar lists your calendars and those shared with you. A click shows or hides a calendar. There's also the **Birthdays** calendar, which is created automatically from the birthdays and anniversaries of your contacts.

### Events

**New** and **New event**, or a click into an empty slot, creates an event. Besides **Title**, **Start** and **End** (or **All day**) there are **Location**, **Note**, **Attendees**, **Reminders** and **Repeat**.

In the week and day views you move events with the mouse and change their length at the bottom edge, in steps of 15 minutes.

### Repeating events

Under **Repeat** choose **Daily**, **Weekly** (on certain weekdays) or **Yearly**, with an interval like "every 2 weeks" and an end: **Never ends**, **After a number of times** or **On a date**. Rules created by another program that FerrumCloud can't show are kept as a **Custom rule**, unchanged.

When you change or delete a repeating event, FerrumCloud asks: **Only this one**, **This and all following** or **All**. If you drag a single occurrence with the mouse, only that one changes.

### Reminders

A reminder comes **At start** or some minutes, hours or days before, as a notification in the bell and, if enabled, on your phone. For birthdays and anniversaries from your contacts, FerrumCloud reminds you the day before from 9 in the morning.

### Tasks

In the **Tasks** view, type a new task and press <kbd>Enter</kbd>. Tasks have a due date and a **Priority** and can be ticked off. **Show done** brings ticked-off tasks back into view. Tasks sync with your phone as well.

### Invitations

If you have a mailbox with SMTP set up, FerrumCloud can send invitations by mail. Add **Attendees** and turn on **Send invitations**. When you save, everyone gets an invitation; changes and cancellations go out the same way, and you see on the event who has accepted or declined. You answer incoming invitations right in [Mail](06-mail.html#invitations).

### Events for documents and mail

You can link an event to a document, such as the due date of an invoice: with **Create an event for this document** in the context menu of your files, or **Event** on a card in the inbox. The event then shows a link to the document. Events can be linked to mail in the same way, see [Events from mail](06-mail.html#events-from-mail).

### Managing and sharing calendars

**New calendar** creates another one, with name, color and **Contains** (**Events and tasks**, **Events only** or **Tasks only**). In **Edit calendar** you share it with other accounts under **Shared with**: readers see the events, writers can also change them. There you'll also find **Export (.ics)** and **Import (.ics)**.

## Syncing with your phone and Thunderbird

Phones, tablets and Thunderbird sync contacts and calendars over CardDAV and CalDAV. They don't sign in with your normal password but with an **app password**. There are two reasons for that: these programs can't handle a second factor, and you can give every device its own password and revoke it on its own if the device gets lost.

In the account menu, open **Devices and app passwords**; it's a page in the **Account** area (see [Welcome](01-welcome.html)). From the calendar, **Set up on your phone** and then **Create app password** take you there too. Under **Device name** enter something like "Phone DAVx5" and click **Create app password**. The password is shown only now; enter it on the device right away. Later the list only shows when it was last used, and you can **Revoke** it.

The page shows the **Address**, your **User name** and has a short guide for each kind of device:

### Android with DAVx5

1. Open DAVx5, choose **Add account** and **Login with URL and user name**.
2. Enter the address, user name and app password. DAVx5 finds address books and calendars on its own.
3. Tick the address books and calendars you want to sync.

### iPhone and iPad

1. **Settings**, **Contacts** (or **Calendar**), **Accounts**, **Add Account**, **Other**.
2. Choose **Add CardDAV Account** (or **CalDAV Account**) and enter the server, user name and app password.
3. Create one account for contacts and one for calendars; the same app password can be used for both.

### Thunderbird

1. In the address book choose **New Address Book** and **Add CardDAV Address Book**; for calendars **New Calendar** and **On the Network**.
2. Enter user name and address, then the app password when Thunderbird asks for it.
3. Select the address books or calendars it found.

> **Tip:** Syncing needs HTTPS. If FerrumCloud runs without it, the page points that out, because the app password would then travel unencrypted, and many phones refuse to sync anyway.

### Subscribing to birthdays

**Set up on your phone** at the bottom of the calendar sidebar is a page of its own with the address and user name for CalDAV. For programs without CalDAV it has a section **Subscribe to birthdays**: **Create address** gives you a secret address where your birthday calendar can be subscribed to as an iCal feed. The address is shown only once. **Create a new address** invalidates the old one, **End subscription** switches it off.
