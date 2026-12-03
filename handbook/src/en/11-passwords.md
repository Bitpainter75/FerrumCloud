---
title: Passwords
nav: Passwords
description: The password vault with one-time codes, attachments, generator, import and export, sharing with your family, fingerprint unlock, recovery key and moving servers
---

# Passwords

**Passwords** is your own password vault: logins with username, password and address, one-time codes for the second factor of other services, and secure notes, such as the Wi-Fi password for guests. Whatever you share, others can only read.

![The vault with the list, one-time codes and an open entry](images/vault.png)

The vault is encrypted and decrypted only in your browser. On the server, in the database and in every backup your entries exist only in encrypted form, titles included. Not even an administrator can read them. That has a flip side you should know: without your password and without your recovery key, nobody can get the entries back.

> **Tip:** The vault needs a secure connection (HTTPS), because the browser only offers its encryption there. Over a plain http address in your home network the page shows a hint instead of the vault.

## Setting up the vault

When you open **Passwords** for the first time, FerrumNix asks for your **sign-in password**. There is no separate vault password: the vault opens with the same password you sign in with. The server checks it once, so the vault really is bound to your sign-in password.

![Setting up the vault](images/vault-setup.png)

Right after that FerrumNix shows your **recovery key**: 32 characters in groups of four. It is shown only this once. Copy it, keep it with **Save as file** or **Print** it, and store it away from your devices, for example printed with your papers. Only once you have saved it one of these ways and ticked the box can you continue to the vault.

![The recovery key after setting up](images/vault-recovery.png)

What the key is for: if an administrator resets your password, for example because you forgot it, the vault no longer opens with the new password, only with the recovery key. After that FerrumNix binds it to your current password again. You can create a new key at any time under **Tools**, **Settings**; the old one then stops working.

## Unlocking and locking

After every reload of the page the vault is locked. To open it you enter your sign-in password; your browser already notices a wrong password. **Open with recovery key** works with the key instead.

![The locked vault](images/vault-locked.png)

The vault locks with **Lock** in the bar, when you sign out, when you reload, and automatically after a while without use. You choose how long under **Tools**, **Settings** in **Lock automatically after** (default 15 minutes).

If your account has a second factor, you can also turn on **Require a second factor code to unlock** there. The server then hands out the encrypted vault only after a fresh code from your authenticator app. This protects you if someone sits at your signed-in device and knows your password. Turning it off needs a code as well.

### Unlocking with fingerprint or face

On the phone and the computer the vault also unlocks without the password, with your fingerprint, face or the device PIN. To do so, set up a passkey once on every device under **Tools**, **Settings**, **Unlock with fingerprint or face**: check the device name, enter your sign-in password, choose **Set up on this device** and confirm on the device. From then on the locked vault shows **Unlock with fingerprint** at the top; the password stays below as a second way.

![Devices that unlock with a fingerprint in the settings](images/vault-passkeys.png)

How it works: when you confirm, the device produces a secret value that never leaves it. Your browser turns it into a key and wraps your vault key with it; only this wrapped key is stored on the server. Before the server hands it out, it checks that this very device has confirmed with fingerprint or face. That confirmation is a strong second factor in itself, so unlocking with a fingerprint does not ask for a code as well.

- This needs HTTPS and a browser that supports the PRF extension for passkeys (current versions of Chrome, Edge and Safari, on Android with Google Password Manager). If a device cannot do it, the page shows a calm hint and the password stays the way to unlock.
- The list shows every device set up, with the time it was set up and last used, at most ten. **Remove** takes fingerprint unlocking away from a device, for example when it got lost.
- If an administrator sets a new password for you, your device still opens the vault with the fingerprint; it is your own device. If you enter the new password below at that moment, the password works again afterwards too. Changing your own password or creating a new recovery key keeps everything set up as well.

## Entries

**New** offers **New login**, **New secure note** and **New group**. A login has a title, username, password, one or more addresses, notes, tags, an optional one-time code and **Custom fields** (such as a PIN, hidden if you like). Mark entries you often need as **Favorite**.

![Editing an entry](images/vault-edit.png)

The list shows the title and username of each entry, and for entries with a one-time code the current code with a small ring that shows the time left. On the right you see the selected entry with buttons to **Copy** the username, password, code and address. Passwords stay hidden until you click the eye. FerrumNix clears what you copied from the clipboard after 30 seconds, as long as the page is still in front then. When a password changes, the last five are kept as **Previous passwords**.

On the left you find **All**, **Favorites**, **With TOTP** and **Notes**, below them your **Groups**, what is **Shared with me**, and your **Tags**. The search field at the top searches titles, usernames, addresses and tags, never passwords. The arrow keys move through the list.

### Quick copy

You can copy the username, password and one-time code straight from the list without opening the entry. On the computer three small buttons appear as soon as the mouse is over a row or the row is selected; on the phone they always sit on the right of the row. The keyboard is even faster: in the list, <kbd>U</kbd> copies the username, <kbd>P</kbd> the password and <kbd>C</kbd> the one-time code of the selected entry. A right click, or a long press on the phone, opens a menu with the same commands. Here too FerrumNix clears the clipboard after 30 seconds. Shared entries work just the same, since copying is only reading.

![Quick copy in the list](images/vault-quickcopy.png)

### Attachments

You can attach files to an entry, such as the scan of an ID card, a recovery file or a photo of the router with its Wi-Fi password. The right panel and the **Edit** dialog have **Attach file** for this; on the computer you can also drop files on the area or paste them there with <kbd>Ctrl</kbd>+<kbd>V</kbd>, on the phone **Take photo** takes a picture right away. **View** opens pictures and PDF in the viewer, anything else you download.

Attachments are encrypted in your browser like the entries, each with a key of its own. On the server they are only encrypted files in the data folder; name, type and size are encrypted as well. They are part of the backup of FerrumNix itself. Each file may be at most 25 MB (less if the installation limits uploads further), each entry can have 20 attachments and each account 1 GB in total. Whoever an entry is shared with can view and download its attachments, but cannot add or delete any.

### Duplicating entries

**Duplicate** in the right panel (or in the row menu) creates a new entry with the same details, the title marked "(copy)", in the same group, with all attachments but without the previous passwords. The copy opens for editing right away. For an entry shared with you the button reads **Copy to my vault**: the copy then belongs to you alone, with no link to the original.

### One-time codes (TOTP)

Many services offer a second factor with one-time codes. You add its secret key in the **One-time code (TOTP)** field in one of these ways:

- type the secret key or paste an `otpauth://` link and press **Apply**,
- **QR code from image**: choose a picture or screenshot of the QR code,
- on the computer, paste a screenshot into the field with <kbd>Ctrl</kbd>+<kbd>V</kbd> or drop a picture onto it,
- on the phone, tap **Camera** and simply hold the QR code in view.

If the QR code also names the service and your account, FerrumNix fills in the title and username right away. Your browser calculates the codes itself; the server never sees them. The secret key is usually given in Base32 (letters and the digits 2 to 7). Some services give it as hex or as a plain string, though: then the field offers **Key format** with **Base32 (default)**, **Hex** and **Text** and suggests one that fits the input. The preview next to it shows the code before you apply it, so compare it with the service. Imports convert such keys too, and the preview says how many there were. **Settings** in the field lets you adjust the algorithm, digits and seconds in case a service uses something other than the usual six digits every 30 seconds.

## Generator

**Tools**, **Generator** creates strong passwords: either from **Characters** (length, upper and lower case, digits, symbols, optionally without look-alike characters) or as a **Passphrase** made of several words that is easier to type. The meter below estimates the strength. In an entry's dialog, the dice next to the password opens the same generator, and **Use** puts the result in.

![The password generator](images/vault-generator.png)

## Groups and sharing

**Groups** help you sort entries, such as **Streaming** or **Household**. An entry belongs to at most one group; **Group** in the right panel moves it. A group can only be deleted while it is empty: as long as it still holds entries, **Delete group** is disabled and tells you how many. Move or delete them first.

You can share groups and single entries with other accounts, with individual people or with a group of accounts from the account management (such as **Family**). **Share** opens the dialog; choose an account or a group under **Share with**. When you share a group, the recipients see all entries in it, including ones you add later.

![Sharing a group](images/vault-share.png)

Shared entries are **read only** for the recipients: they can view, copy and see the one-time code, but cannot change, move or delete anything. The server checks this on every request. Recipients find the entries under **Shared with me**, sorted by owner and group and marked with an eye.

![A shared entry as the recipient sees it](images/vault-shared.png)

Sharing keeps everything encrypted as well: every account with a vault has its own key pair, and your browser wraps the key of the entry or group for each recipient. Two things follow from this:

- People who have not set up a vault yet cannot receive anything yet. The dialog then says **has not set up a vault yet**.
- If someone joins later (sets up a vault or becomes a member of the group of accounts), they show as **waiting for the owner**. The next time you open your vault, your browser takes care of it in the background.

**Remove** in the dialog takes away someone's access. For groups your browser then renews the group key, so an old key is of no further use. Whatever the person could see before, however, they may still know: change important passwords when you take away someone's access. When you delete an entry (with its attachments) or an empty group, it disappears for everyone.

### Fingerprint

Under **Settings** you see the **Fingerprint of your key**, and in the share dialog the one of the chosen recipient. If you want to be really sure, compare both another way (in person or on the phone). If they match, nobody, not even the server, slipped in a different key.

## Import and export

Under **Tools**, **Import** you bring in passwords from a file:

- JSON export of Bitwarden or Vaultwarden (export without encryption), with folders as tags, notes, custom fields and one-time codes,
- CSV from Bitwarden, Chrome, Firefox or KeePassXC,
- a KeePass file (`.kdbx`, KDBX 3.1 or 4, for example from KeePass, KeePassXC or KeePassDX),
- an encrypted export from FerrumNix (with its password).

The file is read only in your browser and encrypted before anything goes to the server. Beforehand you see how many entries were recognized and can choose a group as the target. Delete an unencrypted export file afterwards.

### KeePass files

When you choose a `.kdbx` file, the page asks for the **Password of the KeePass file**, a **key file** or both, depending on how the file is protected. Password, key file and content stay in your browser. If they do not match, the page tells you and you try again. Files that also require the Windows user account or challenge-response (such as a YubiKey) cannot be opened; remove that protection in KeePass or KeePassXC first.

This is what comes over:

- Title, user name, password, address and notes; further addresses (`KP2A_URL`) as further addresses.
- Custom fields as fields; protected fields are hidden afterwards.
- The group becomes the first tag, with subgroups as a path such as `Internet/Shops`; the tags from KeePass are added as further tags, the tag `favorite` makes the entry a favorite.
- One-time codes from the field `otp` (KeePassXC), from `TimeOtp-...` (KeePass) and from `TOTP Seed` (older KeePassXC). What cannot be read as a one-time code stays as a hidden field.
- Passwords of earlier versions go into the password history (the last five).
- Attachments are imported, encrypted, as far as they fit the vault's limits (25 MB per file, 20 per entry); the page counts the others.
- An expiry date appears as the field `Expires` on the entry.
- Entries without user name, password, address and one-time code become notes.
- The KeePass file's recycle bin is skipped.

Before importing you see the summary: format, skipped entries from the recycle bin, attachments and converted one-time code secrets.

From an authenticator app you bring in many accounts at once: export them there as a QR code (`otpauth-migration`) and read it under **From an authenticator app**, as a picture, a pasted screenshot or with the camera. Each account becomes an entry of its own with a one-time code.

**Export** writes your own entries to a file; entries others shared with you are not included.

- **Encrypted** is the recommended way: the file is protected by a password of its own, includes the attachments and can be imported here again.
- **As KeePass file (KDBX)** writes a file that KeePass, KeePassXC, KeePassDX and FerrumNix open: KDBX 4 with Argon2id (64 MB of memory) and AES-256, protected by a password of its own (enter it twice, the page shows its strength). Optionally FerrumNix also creates a key file; save it right after the export with **Save key file** and keep it apart, the file does not open without it. The first tag decides the group (`A/B` becomes a group tree), further tags become tags, favorites get the tag `favorite`, hidden fields protected fields, one-time codes the field `otp`; attachments and the password history are included. Because the file holds all passwords, FerrumNix asks twice.
- **Unencrypted (Bitwarden JSON)** is meant for moving to another program. It holds all passwords in plain text, so FerrumNix asks twice. This format cannot carry attachments, they are missing from it (the page points this out). An import from Bitwarden brings no attachments either, they are separate files there.

For the curious, the format of the encrypted file: a JSON object with `format` (`ferrumnix-vault-export`), `version` (1), `kdf` (PBKDF2 with SHA-256, `iterations` and `salt` in base64url), `cipher` (AES-256-GCM), `aad`, `iv` and `data` (both base64url). Decrypted, `data` is JSON with `items`, each with `type`, `entry` and, if present, `attachments` (each with `name`, `type` and the content in `data` as base64).

## Moving to a new server

The vault depends only on your password and your recovery key, not on the server and not on the `secret.key` file. If you move FerrumNix with its database to another machine, your vault opens there as usual, even if `secret.key` should be missing (unlike stored mail passwords, for example).

If an older backup of the database is restored, the state of that backup applies: the vault then opens with the password you had back then, or with the recovery key that was valid back then.

## Deleting the vault

If you lost both your password and your recovery key, nobody can get at the entries any more, not even an administrator. Then all that is left is a fresh start, and an administrator does it: in the account management with **Reset password vault** (see [Administration](13-administration.html)). All entries including attachments, groups, shares and the devices that unlock with a fingerprint disappear for good; you get a notice and then set up a new vault. You cannot delete your vault yourself, so that a hijacked session cannot destroy it with one click.

## On the phone

On the phone the list and the entry alternate as in Mail and Contacts: a tap opens the entry, the cross takes you back to the list. The quick copy buttons sit on the right of every row. New one-time codes are easiest to add with **Camera**, attachments with **Take photo**.

If you installed FerrumNix as an app, a long press on the app icon offers **Passwörter**, which leads straight into the vault. Unlocked with your fingerprint, it is open within seconds.

![The vault on the phone](images/phone-vault.png)
