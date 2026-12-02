---
title: Passwords
nav: Passwords
description: The password vault with one-time codes, generator, import and export, sharing with your family, recovery key and moving servers
---

# Passwords

**Passwords** is your own password vault: logins with username, password and address, one-time codes for the second factor of other services, and secure notes, such as the Wi-Fi password for guests. Whatever you share, others can only read.

![The vault with the list, one-time codes and an open entry](images/vault.png)

The vault is encrypted and decrypted only in your browser. On the server, in the database and in every backup your entries exist only in encrypted form, titles included. Not even an administrator can read them. That has a flip side you should know: without your password and without your recovery key, nobody can get the entries back.

> **Tip:** The vault needs a secure connection (HTTPS), because the browser only offers its encryption there. Over a plain http address in your home network the page shows a hint instead of the vault.

## Setting up the vault

When you open **Passwords** for the first time, FerrumCloud asks for your **sign-in password**. There is no separate vault password: the vault opens with the same password you sign in with. The server checks it once, so the vault really is bound to your sign-in password.

![Setting up the vault](images/vault-setup.png)

Right after that FerrumCloud shows your **recovery key**: 32 characters in groups of four. It is shown only this once. Copy it, keep it with **Save as file** or **Print** it, and store it away from your devices, for example printed with your papers. Only once you have saved it one of these ways and ticked the box can you continue to the vault.

![The recovery key after setting up](images/vault-recovery.png)

What the key is for: if an administrator resets your password, for example because you forgot it, the vault no longer opens with the new password, only with the recovery key. After that FerrumCloud binds it to your current password again. You can create a new key at any time under **Tools**, **Settings**; the old one then stops working.

## Unlocking and locking

After every reload of the page the vault is locked. To open it you enter your sign-in password; your browser already notices a wrong password. **Open with recovery key** works with the key instead.

![The locked vault](images/vault-locked.png)

The vault locks with **Lock** in the bar, when you sign out, when you reload, and automatically after a while without use. You choose how long under **Tools**, **Settings** in **Lock automatically after** (default 15 minutes).

If your account has a second factor, you can also turn on **Require a second factor code to unlock** there. The server then hands out the encrypted vault only after a fresh code from your authenticator app. This protects you if someone sits at your signed-in device and knows your password. Turning it off needs a code as well.

## Entries

**New** offers **New login**, **New secure note** and **New group**. A login has a title, username, password, one or more addresses, notes, tags, an optional one-time code and **Custom fields** (such as a PIN, hidden if you like). Mark entries you often need as **Favorite**.

![Editing an entry](images/vault-edit.png)

The list shows the title and username of each entry, and for entries with a one-time code the current code with a small ring that shows the time left. On the right you see the selected entry with buttons to **Copy** the username, password, code and address. Passwords stay hidden until you click the eye. FerrumCloud clears what you copied from the clipboard after 30 seconds, as long as the page is still in front then. When a password changes, the last five are kept as **Previous passwords**.

On the left you find **All**, **Favorites**, **With TOTP** and **Notes**, below them your **Groups**, what is **Shared with me**, and your **Tags**. The search field at the top searches titles, usernames, addresses and tags, never passwords. The arrow keys move through the list.

### One-time codes (TOTP)

Many services offer a second factor with one-time codes. You add its secret key in the **One-time code (TOTP)** field in one of these ways:

- type the secret key or paste an `otpauth://` link and press **Apply**,
- **QR code from image**: choose a picture or screenshot of the QR code,
- on the computer, paste a screenshot into the field with <kbd>Ctrl</kbd>+<kbd>V</kbd> or drop a picture onto it,
- on the phone, tap **Camera** and simply hold the QR code in view.

If the QR code also names the service and your account, FerrumCloud fills in the title and username right away. Your browser calculates the codes itself; the server never sees them. **Settings** in the field lets you adjust the algorithm, digits and seconds in case a service uses something other than the usual six digits every 30 seconds.

## Generator

**Tools**, **Generator** creates strong passwords: either from **Characters** (length, upper and lower case, digits, symbols, optionally without look-alike characters) or as a **Passphrase** made of several words that is easier to type. The meter below estimates the strength. In an entry's dialog, the dice next to the password opens the same generator, and **Use** puts the result in.

![The password generator](images/vault-generator.png)

## Groups and sharing

**Groups** help you sort entries, such as **Streaming** or **Household**. An entry belongs to at most one group; **Group** in the right panel moves it.

You can share groups and single entries with other accounts, with individual people or with a group of accounts from the account management (such as **Family**). **Share** opens the dialog; choose an account or a group under **Share with**. When you share a group, the recipients see all entries in it, including ones you add later.

![Sharing a group](images/vault-share.png)

Shared entries are **read only** for the recipients: they can view, copy and see the one-time code, but cannot change, move or delete anything. The server checks this on every request. Recipients find the entries under **Shared with me**, sorted by owner and group and marked with an eye.

![A shared entry as the recipient sees it](images/vault-shared.png)

Sharing keeps everything encrypted as well: every account with a vault has its own key pair, and your browser wraps the key of the entry or group for each recipient. Two things follow from this:

- People who have not set up a vault yet cannot receive anything yet. The dialog then says **has not set up a vault yet**.
- If someone joins later (sets up a vault or becomes a member of the group of accounts), they show as **waiting for the owner**. The next time you open your vault, your browser takes care of it in the background.

**Remove** in the dialog takes away someone's access. For groups your browser then renews the group key, so an old key is of no further use. Whatever the person could see before, however, they may still know: change important passwords when you take away someone's access. When you delete an entry or a group, it disappears for everyone.

### Fingerprint

Under **Settings** you see the **Fingerprint of your key**, and in the share dialog the one of the chosen recipient. If you want to be really sure, compare both another way (in person or on the phone). If they match, nobody, not even the server, slipped in a different key.

## Import and export

Under **Tools**, **Import** you bring in passwords from a file:

- JSON export of Bitwarden or Vaultwarden (export without encryption), with folders as tags, notes, custom fields and one-time codes,
- CSV from Bitwarden, Chrome, Firefox or KeePassXC,
- an encrypted export from FerrumCloud (with its password).

The file is read only in your browser and encrypted before anything goes to the server. Beforehand you see how many entries were recognized and can choose a group as the target. Delete an unencrypted export file afterwards.

From an authenticator app you bring in many accounts at once: export them there as a QR code (`otpauth-migration`) and read it under **From an authenticator app**, as a picture, a pasted screenshot or with the camera. Each account becomes an entry of its own with a one-time code.

**Export** writes your own entries to a file; entries others shared with you are not included.

- **Encrypted** is the recommended way: the file is protected by a password of its own and can be imported here again.
- **Unencrypted (Bitwarden JSON)** is meant for moving to another program. It holds all passwords in plain text, so FerrumCloud asks twice.

For the curious, the format of the encrypted file: a JSON object with `format` (`ferrumcloud-vault-export`), `version` (1), `kdf` (PBKDF2 with SHA-256, `iterations` and `salt` in base64url), `cipher` (AES-256-GCM), `aad`, `iv` and `data` (both base64url). Decrypted, `data` is JSON with `items`, each with `type` and `entry`.

## Moving to a new server

The vault depends only on your password and your recovery key, not on the server and not on the `secret.key` file. If you move FerrumCloud with its database to another machine, your vault opens there as usual, even if `secret.key` should be missing (unlike stored mail passwords, for example).

If an older backup of the database is restored, the state of that backup applies: the vault then opens with the password you had back then, or with the recovery key that was valid back then.

## Deleting the vault

If you lost both your password and your recovery key, nobody can get at the entries any more, not even an administrator. Then all that is left is **Delete vault** (under **Settings**, or in the locked vault via **Lost the key? Delete vault**): all entries, groups and shares disappear for good, and you can start over.

## On the phone

On the phone the list and the entry alternate as in Mail and Contacts: a tap opens the entry, the cross takes you back to the list. New one-time codes are easiest to add with **Camera**.

![The vault on the phone](images/phone-vault.png)
