---
title: Administration
description: For administrators: settings, accounts and groups, areas and access, library folders, backup and restore, transfer to server, system, diagnostics and emergency access
---

# Administration

This chapter is for administrators, the people who set up and look after FerrumCloud. You reach everything here through the last entry on the rail, **Settings**. Its side bar lists **Settings**, **Accounts**, **Areas**, **Transfer to server** and **System**, with the pages of the **Backup** below.

Administrators always need a second factor. And even as an administrator you don't see other people's personal areas, mail, bookmarks or calendars unless they share them with you.

## Settings

![The settings of the installation](images/settings.png)

The **Settings** page applies to the whole installation. Every change takes effect immediately, without a restart. Values set in the container's environment are shown but can only be changed there.

| Section | What you set |
|---|---|
| **General** | **Name of the installation** (sign-in page, browser tab), **Public address** (start of share links and published sites), **Default language**, **Default theme**, **Default accent color** and your own **Logo** |
| **Times and limits** | **Keep the trash for (days)**, **Stay signed in for (days)**, how often folders are checked for changes, **Notice changes right away**, **Largest file to upload (MB)**, **Versions kept per page** |
| **Documents and text recognition** | **Text recognition** on or off, **Languages for text recognition**, how often inboxes and mailboxes are checked, the size of sent attachments, **Default folder for filing** |
| **Security** | **Second factor for everyone**, **Shortest password (characters)**, **Allow share links**, **Longest validity of share links (days)** |
| **New accounts** | **Sections for new accounts**: which sections a newly created account gets switched on (see [Account sections](#account-sections)) |
| **Database snapshot** | **Folder for snapshots** and **Keep snapshots for (days)** |
| **Bookmarks** | **Fetch title and icon from the home network too** |
| **Watch** | **Interval for new watches (minutes)**, **Largest release file (MB)**, **Watch pages in the home network too** |
| **Diagnostics** | **Write a diagnostic log**, **Detail**, **Keep logs (days)** |

Your own **Logo** (PNG, JPEG, WebP or SVG up to 1 MB) appears in the side bar, on the sign-in page, on share pages, in the browser tab and on published sites without a logo of their own.

### The database snapshot

Every night FerrumCloud writes a copy of its database, to `data/backup` by default, and keeps it for seven days. If you choose another folder, only administrators should be able to read it: a snapshot holds everything in the database, including password hashes and the details of every account. Personal areas aren't accepted for this at all.

## Accounts and groups

![Managing accounts](images/accounts.png)

Under **Accounts**, **New user** creates an account: username and password. For existing accounts there are:

- **Set password**: a new password; all sessions of this account are ended
- **Make administrator** and **Revoke administrator**; there must always be one administrator left
- **Reset second factor**, if the phone got lost for example; the account sets it up again at its next sign-in
- **Reset password vault** (only for accounts with a vault, never for yourself): the fresh start when someone has lost both password and recovery key. All entries including attachments, groups, shares of this account and the devices that unlock with a fingerprint are deleted for good; whatever the account had shared, the others no longer see. Type the username to confirm. You cannot read anything in the process, the entries stay encrypted to the end. The account gets a notice and then sets up a new vault
- **Delete**

When deleting, FerrumCloud asks what should happen to the personal area. **Keep the files** (the default) turns it into a shared area "Ehemals ..." that only administrators see at first. **Delete the files for good** removes it; for that you have to type the username to confirm.

Under **Groups** you bundle accounts, such as "Family". You can then give permissions and shares to the whole group. New members get them immediately.

### Account sections

![Sections of an account](images/account-sections.png)

**Account sections** next to an account (yours as well) decides which parts of FerrumCloud it can use: Overview, Files, Documents, Wiki, Books, Music, Bookmarks, Watch, Mail, Contacts, Calendar and Passwords. Every switch applies immediately. New accounts get whatever is switched on under **Settings** in the section **New accounts** at **Sections for new accounts**; by default everything is on.

- Disabled sections disappear from the icon bar, the bottom bar and the drawer, from the overview, the search across everything and the context menus. If the account opens one of their addresses, it sees the notice "Not enabled".
- The server blocks them as well, including the apps on phones and computers: contacts and calendars via DAVx5, iOS or Thunderbird and the bookmark sync with Floccus stop answering.
- **Documents**, **Wiki** and **Books** need **Files**. If it is off, they are greyed out and count as off. Without Files, **Music** only shows Lyrion. Without Files the account's share links behave as expired, without Wiki its published sites; the start page is then the overview or the first enabled section.
- Mailboxes can be managed as long as **Mail** or **Documents** is on. Without Mail there is no mail client, without Documents no fetching of mail into the inboxes.
- Background work for the account rests: watches are not checked, mailboxes are not fetched into the inboxes, calendar reminders and birthdays are not announced.
- Data is never deleted. Switch a section back on and everything is there again.

Settings, accounts, system, backup, storage areas and deploy to server always stay with administrators, even if you switch off your own sections. Likewise the pages of your own account (appearance, password, devices) stay available to every account.

## Areas and access

![The areas page](images/areas.png)

You open the **Areas** page under **Settings** with the **Areas** entry in the side bar, below **Accounts**. It shows every shared area and server folder. Personal areas are managed by their owners. **Refresh** and **Rescan all** are at the top of the bar.

**New area** creates:

- a **shared area**: just a **Name**; the folder is created in FerrumCloud's data directory
- a **server folder**: additionally, under **Folder on the server**, an absolute path to an existing folder, such as a NAS share mounted into the container. The files stay where they are. You don't have to type the path: **On the server** opens the server folder picker (see below) and fills it in; if the name is still empty, it becomes the folder name.

Under **Access** you see for each area who may use it; without an entry it's **Administrators only**. **Permissions for the whole area** grants **Read**, **Read and write** or **Manage permissions** to accounts and groups. Finer permissions on single folders are set in your files as usual, with **Permissions**.

**Remove area** takes an area out of FerrumCloud; the files on disk aren't touched. **Rescan all** brings the search index back in line with the disk if something seems to be missing.

Under **Orphaned folders** you find personal folders of accounts that were deleted earlier. **Take over** turns one into a shared area, **Delete for good** removes it after you type the folder name.

> **Tip:** If FerrumCloud runs on your NAS, mount the shares you want to see in FerrumCloud under `/nas/...` in the compose file and then add them here as server folders. Set `PUID` and `PGID` so that FerrumCloud is allowed to write there.

## Assigning library folders

Every account chooses its own music and book folders. As an administrator you can additionally assign folders to all accounts, to groups or to single accounts, such as the family's shared music collection. They then show up for the chosen accounts under **From the administrator**, next to their own folders.

You can assign them in two places: on your own **Music folders** or **Book folders** page, with **Assign to other accounts** next to a folder, and under **Accounts** in the **Library folders** section with **Assign folder**. Under **For whom** choose **All accounts**, groups or single accounts, or a mix.

An assignment doesn't grant permissions: a folder only counts for accounts that may read it. The list tells you how many accounts lack read access.

## Backup

![The backup overview with the details panel of a plan](images/backup.png)

FerrumCloud backs up the server itself, with BorgBackup: to a Hetzner Storage Box, another SSH server or a locally mounted disk. Backups are deduplicated and encrypted. The **Backup** section has these pages:

| Page | Contents |
|---|---|
| **Overview** | For each plan its state, last and next run, newest archive and used space; **Back up now**; the latest runs |
| **Plans** | What is backed up where and when, and how many archives are kept |
| **Repositories** | Borg's storage locations |
| **Archives** | Browse the contents of backups, compare two archives and restore |
| **SSH keys** | Keys for connecting to SSH targets |
| **Restore without FerrumCloud** | A guide for when things go wrong |

### Setting up in three steps

1. **SSH keys**: **New**, **Generate key** creates a new one. **Copy public key** and add it on the target, in `.ssh/authorized_keys` for a Storage Box. The page has a short guide for that. Use **New**, **Import existing** for an existing key without a passphrase.
2. **Repository**: **New**, **Create new** creates an empty repository, **Attach existing** uses one that already exists, including ones from other programs; the old archives stay readable, and FerrumCloud keeps backing up there. Enter the type (SSH or local folder), **Address**, **SSH key** and **Passphrase**, and check with **Test connection**. For a local repository, pick the folder with **Choose a folder on the server**; for a new one, append the name of the new folder to the chosen one, Borg creates it. **Defaults for new plans** holds pruning (default: 30 daily archives), exclusions and compression (default zlib); a new plan on this repository takes them, and you change them in the plan afterwards.
3. **Plan**: **New plan** sets what is backed up and where to.

> **Tip:** Right after creating a repository, save its repository key with **Export key** and keep it together with the passphrase in a separate place. Without both, nobody can get at the backup any more, including you.

### A plan

A plan has several parts:

- **Target**: **One repository for everything**, or **One repository per folder** below a **Base address**. With the second kind, **Create missing repositories** lets FerrumCloud create new ones as needed. If the base is a local folder, pick it with **Choose a folder on the server**.
- **Sources**: a **Fixed list of folders**, or all folders below a **Root folder**, either only certain ones (**allow list**) or all except certain ones (**deny list**). The **Preview** shows which folders are found right now. You don't need to know the path: **Choose from files** opens the folder picker of the files and fills in the path where the folder lives on the server (such as `/nas/Photos`). **Choose a folder on the server** instead shows every folder FerrumCloud sees inside the container, including ones that aren't an area of your files (such as `/volume1/docker`); in the fixed list each chosen folder is added as a new line, duplicates aren't.

![The server folder picker](images/server-folder.png)

The **server folder picker** is for administrators only. On the left are the starting points: FerrumCloud's **Data directory**, the server folders of your files, `/nas` if it exists, and the **Root (/)**. At the top you can type a path and go there with **Open**, below are the breadcrumbs. A click selects a folder, double click or Enter opens it, Backspace goes up one level; on a phone a tap opens it. **Choose this folder** takes the selected folder, otherwise the one you are in. Only folders are shown, never files. Symlinks and system folders like `/proc`, `/sys`, `/dev` and `/run` are greyed out and can't be opened. If FerrumCloud may not read a folder, a note says so; then check the permissions on the server (`PUID`, `PGID`).
- **Back up FerrumCloud itself**: includes FerrumCloud's data directory, with `secret.key` and a fresh snapshot of the database taken right before every backup. Caches (thumbnails, music, Borg), logs, temporary files and the database copies made before updates stay out, since they can be recreated.
- **Excludes and compression**, plus the **Archive name**. One pattern per line, such as `sh:**/.cache` for every `.cache` folder with its contents; a new plan starts with a list of common exclusions (caches, `node_modules`, `@eaDir`, `#snapshot`, trash folders, `Thumbs.db`, `tmp`), and **Add default exclusions** adds missing ones.
- **Schedule**: **Daily** or **Weekly** at a set time, **Hourly** or **Manual only**. Hourly runs the plan **every n hours** (1 to 12), optionally only within a **time window**: the first backup at the first time, then at the chosen interval, with the last time included. From 07:00 to 22:00 every 3 hours therefore means 07:00, 10:00, 13:00, 16:00, 19:00 and 22:00; without a window it runs around the clock from 00:00 (every 3 hours: 00:00, 03:00, 06:00 and so on). A window may span midnight, such as 22:00 to 06:00. The clock time of the server's time zone applies, also on the days the clocks change.
- **Pruning**: how many hourly, daily, weekly, monthly and yearly archives are kept, plus optionally all of the last few days. **Hourly** may stay empty; with an hourly schedule you should enter something there (such as 24), otherwise pruning keeps only the last archive of each day. The values come from the repository's defaults; otherwise they're empty and required.
- **Check repositories (borg check)**: **Monthly**, **Weekly**, **After every backup** or **Never**, each time right after a scheduled backup. With an hourly schedule **After every backup** means up to 24 checks a day; **Weekly** or **Monthly** is usually enough there.
- **Test restore after every scheduled backup**: restores a random file from the new archive and compares the size, without writing anything.
- **Catch up on missed backups once the source is available**: a missing or empty source folder, such as a share that isn't mounted, is skipped instead of being saved empty; FerrumCloud then checks every five minutes and starts the plan as soon as all sources are back.
- **Prune after the backup** and **Then free up space**: both are on by default and can be turned off, for example when another program takes care of it.

Clicking a plan, on the **Overview** or under **Plans**, selects it. Its details panel appears on the right: state, target, schedule, last and next run, last check, newest archive, used space and its repositories (a click opens their **Archives**). Above them are **Back up now** and **Edit**, below those **Check now** and **Test restore**, with the bin for deleting at the top next to the cross; below them the **History** with the plan's last 50 runs: kind (backup, check, test restore), state, start, duration and message. Clicking a run expands it and shows its log; a running one shows its progress live there and can be cancelled. The panel's width is adjustable, the cross closes it and the i button on the right of the bar at the top (next to **Refresh**) brings it back; on a phone it appears as a sheet from the bottom. Clicking a run under **Recent runs** selects its plan and expands the run straight away, and so does a notification about a failed run.

A run shows its progress live, with a log. **Steps** shows how long each step took: clearing locks, backing up, pruning, freeing space, checking for a check run, per repository when there are several. FerrumCloud clears stuck locks first and retries the backup up to three times on temporary errors. Afterwards it prunes and frees space. If a run fails or ends with warnings, every administrator gets a notification.

> **Tip:** The **Backup** tile on the overview warns as long as no plan has **Back up FerrumCloud itself** turned on. Without `secret.key`, all stored mail passwords and backup passphrases are lost after a restore, and nobody with a second factor can sign in any more.

### Checking

Besides the regular check, the details panel of a plan lets you choose **Check now** at any time; under **Repositories** you check a single repository, including **Thorough check (read all data)**. A **Test restore** pulls a random file from the newest archive and compares it, without writing anything.

### Restoring

Under **Archives** choose a repository and an archive and browse its folders. Select files or folders and click **Restore**. FerrumCloud asks **Into which folder of your files?** and creates a new folder there. It never overwrites anything that exists. FerrumCloud remembers the list of archives and the folders of an archive: they appear at once without asking the repository again, and a line above the list shows how old that state is. After a backup or after deleting an archive FerrumCloud fetches the list again by itself, at the latest after one day; if another computer backs up into the same repository, **Refresh** in the bar fetches the current state.

### What has changed?

In the list of archives, **Difference to previous** next to an archive shows what has changed since the archive before it. The previous one is the next older archive of the same series, that is with the same name apart from date and time; if there is none, the button is greyed out. The button next to it (**Compare with ...**) lets you pick any other archive of the same repository; the older of the two then counts as the older archive.

The comparison runs on the server in the background; for large archives on a Storage Box it takes a few minutes. Meanwhile the page shows how many changes have been found so far and how long it has been running, **Cancel** stops it. The result is stored: if you open the same comparison again, it is there at once. While a comparison runs the repository is busy, backups to it wait until it has finished.

![The difference between two archives](images/backup-diff.png)

At the top are the numbers: added, removed and modified files, files where only permissions, owner or time changed, and how much data was added and removed. Clicking a number shows only those entries, a second click shows all again. Below you see which folders changed the most; clicking a folder narrows everything to it, the path above leads back. Folders above the backed up sources are skipped.

The list shows for each entry the kind of change, name and folder and the size of the change. **Filter** in the bar chooses the kinds, **Sort** orders by path or by size of the change, and the search field at the top searches the path. For each entry **Older** brings it back from the older archive (for removed and modified files), **Newer** from the newer one (for added and modified ones). As with restoring above, it lands in a new folder of your files, nothing is overwritten. With very many changes the page shows the first 200,000.

### Restoring without FerrumCloud

For the worst case, when FerrumCloud itself no longer runs, there's the page **Restore without FerrumCloud**. It shows step by step how to get at your data with Borg on any Linux machine, with the right commands for your repositories. You need three things for it that you should keep separately: the passphrase, the exported repository key and an SSH login of your own to the target.

## Transfer to server

With **Transfer to server** you bring a folder of your files to a web server with one click, for example the files of a website you edit in FerrumCloud. The transfer runs over SFTP and signs in with an SSH key from the backup section. On the server the user only needs SFTP, a shell is not required.

### Setting up a target

1. Under **Backup**, **SSH keys** create a key and add its public part to `~/.ssh/authorized_keys` of the user on the web server.
2. On the page **Transfer to server** choose **New target**. It's quicker from your files: **Transfer to server** in the context menu of a folder. If the folder has no target yet, a new one opens with this folder; if it has one, its preview opens right away.
3. Fill in **Folder in your files**, **Server** (name or IP address), **Port** (default 22), **User**, **SSH key** and **Target folder on the server**, for example `/var/www/html`.
4. **Test connection**: FerrumCloud fetches the host key of the server, shows its fingerprint and lists the target folder. Compare the fingerprint with the server (`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`). It's remembered when you save; if the server shows a different one later, every transfer fails until you test and save again. If you change the server or the port, a new test is needed.
5. Save.

There's also:

- **Delete files on the server that are not in the folder**: when off (the default), only new and changed files go to the server. When on, the target folder becomes an exact copy of the folder: everything else in it is deleted. Check the target folder especially carefully then and look at the preview first.
- **Exclusions**: one pattern per line, default `.git/**` and `.DS_Store`. Excluded files are neither transferred nor deleted on the server. FerrumCloud's internal folder and links (symlinks) are never transferred.
- **Transfer automatically**: **Only manually** or at a fixed interval from 15 minutes to once a day.

### Preview and transfer

The **Preview** (magnifier) compares the folder with the server without changing anything and shows what is **New**, what **Changed** and what **Will be deleted**. It compares size and modification time. From the preview you transfer with **Transfer now**. A transfer shows its progress live with a log and can be cancelled; files already transferred then stay on the server. If a transfer fails or ends with warnings, all administrators get a notification. **Runs** lists the last 100 transfers and previews of a target.

If you rename or move the folder in your files, the target follows. If you delete it, the next transfer fails with a clear message; if you restore it from the trash to the same place, it continues. FerrumCloud reads the folder with the rights of the administrator who last saved the target.

### Write access on the server

FerrumCloud signs in as an ordinary user and can't use `sudo`. To let it write into the folder of the web server, it gets the right through the web server's group. On Debian or Ubuntu with the group `www-data` and the user `deploy` it looks like this:

```
sudo usermod -aG www-data deploy
sudo chgrp -R www-data /var/www/site
sudo chmod -R g+w /var/www/site
sudo find /var/www/site -type d -exec chmod g+s {} +
```

The first line adds the user to the group (effective from the next sign in), the second and third give the group the folder with write access, the last makes new files and folders belong to the group as well. New files get the permissions the SFTP service sets, usually read only for the group. If other members of the group should change them too, set the line `Subsystem sftp internal-sftp -u 0002` in `/etc/ssh/sshd_config` and restart the SSH service.

## Connections

Under **Settings**, **Connections** you set up servers that the right half of the [two-pane view](03-files.html#working-with-a-server) can open. The connection uses SFTP; on the server the user only needs SFTP, no shell.

![The Connections page](images/connections.png)

1. Choose **New connection** and enter **Name**, **Server** (name or IP address), **Port** (default 22) and **User**.
2. Choose how to sign in: an **SSH key** from the backup (its public part goes into `~/.ssh/authorized_keys` of the user on the server) or a **Password**. The password is stored encrypted and never leaves the server; a key is still the better choice. When editing, an empty password field keeps the stored password.
3. Optionally enter a **Start folder**, for example `/var/www`; when empty, the half opens the home folder of the user.
4. **Test connection**: FerrumCloud fetches the host key, shows its fingerprint, signs in once and lists the entries of the start folder. Compare the fingerprint with the server (`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`). Saving only works with exactly this fingerprint; if the server shows a different one later, every connection fails until you test and save again.
5. Save. The icon with the two columns opens the storage with this connection on the right.

The targets of [Transfer to server](#transfer-to-server) can be chosen in the switch of the right half as well, with their target folder as start folder; no separate connection is needed for them. What you may do on the server is decided by the permissions of the user there (see [Write access on the server](#write-access-on-the-server)).

## System

![The system page](images/system.png)

The **System** page shows the version and all **Jobs**, the tasks that run regularly in the background: scanning folders, processing inboxes, fetching mail, checking watches, emptying the trash, reading music and so on. You see when each job last ran and whether it had errors, and **Run now** starts it immediately.

### Fonts for the office editor

FerrumCloud brings a set of free fonts for the office editor: DejaVu, Liberation (same widths as Arial, Times New Roman and Courier New), Carlito and Caladea (same widths as Calibri and Cambria), Noto Sans and Noto Serif, Roboto, Open Sans, Lato, Montserrat, Source Sans 3, Source Serif 4, Oswald, Nunito and Inter. Fonts for Chinese, Japanese and Korean are not included.

Put own fonts into the folder `fonts` in the data directory (in the container `/data/fonts`, subfolders are fine; TrueType and OpenType: `.ttf`, `.otf`, `.ttc`, `.otc`). FerrumCloud reads them at start and again as soon as someone opens an office editor after the folder changed. They then appear in the font list, are used for display and in PDF, and only signed-in accounts can fetch them. If the list cannot be built, the built-in one applies and the log names the reason.

### Diagnostics

FerrumCloud keeps an eye on itself. If something gets stuck, because the database doesn't answer or a request runs unusually long, it writes a report to `data/logs` on its own and notifies every administrator.

The **Diagnostics** section lists these reports with **Download** and **Delete**. **Stack dump now** writes a report right away. Turn on a detailed log in the settings with **Write a diagnostic log**. Passwords, the contents of files and mail and other private details never end up in a log.

The log also records playback problems of the music player: dropouts, interruptions, reloads and errors, each with format, position, buffer level and browser, but without titles, file names or paths. If music keeps dropping out, turn on the diagnostic log and look for lines with "music playback".

If the page doesn't answer at all, this command on the server writes a report without stopping anything:

```
docker kill -s USR1 ferrumcloud
```

## Emergency access

If you've forgotten your password and have no recovery code left, a command on the server helps. Use your `PUID` and `PGID` so the database doesn't end up belonging to root:

```
docker compose exec -u 1000:1000 ferrumcloud ferrumcloud reset-access <username>
```

The account gets a new random password, shown once. The second factor is reset, all sessions and app passwords are ended, and at the next sign-in you set up the second factor again.

## About FerrumCloud

In the account menu, **About FerrumCloud** opens a page in the **Account** area. It shows everyone who is signed in the version, the AGPL-3.0 license, a link to the source code and all projects FerrumCloud builds on, with their purpose and license. You also see which external programs are available on the server, such as text recognition or BorgBackup.
