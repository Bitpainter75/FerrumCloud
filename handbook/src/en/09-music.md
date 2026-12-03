---
title: Music
description: Music folders, albums, artists, the player, ratings, playlists, editing tags, converting and Lyrion
---

# Music

In FerrumCloud your music folders become a library of albums, artists and tracks, and a player keeps playing while you move around the app. There's no library to maintain: every folder with music is an album, the details come from the tags of the files, and the cover from the file or a picture in the folder.

Music always plays in the browser on your device. The server only delivers the files.

![Music with album grid and player bar](images/music.png)

## Choosing your music folders

The library only reads folders you choose for it. That way audiobooks, ringtones or soundtracks from videos don't end up among your albums. So the first time you open Music it asks you to **Choose music folders**. That takes you to the **Music folders** page, which you'll find later in the side bar under **Tools**.

![The Music folders page](images/music-roots.png)

**Add folder** picks a folder from your files, including all its subfolders. Folders that no longer exist or that you can no longer read stay in the list with a note but don't count.

Under **From the administrator** are folders an administrator has assigned to you, such as the family's shared music collection. **Show** turns each of them on or off for you.

The first time a large collection is read, a bar shows the progress. Albums and tracks appear bit by bit; you can start listening right away.

> **Tip:** You can play music outside your music folders at any time too: with **Play** or **Add to queue** in the context menu of your files, or **Play folder** for folders.

## The library

The side bar of Music offers:

- **Albums**, **Artists**, **Tracks**, **Genres** and **Years**
- under **Discover**: **Recently added**, **Recently played**, **Most played**, **Top rated** and **Favorites**
- your **Playlists**
- under **Tools**: **Conversions**, **Music folders** and **Tag settings**, each a page of its own
- your Lyrion servers, if you have set any up

The bar at the top always names what you are looking at, such as **Recently played**, **All playlists** or **Albums · Genre: Rock**; the cross after a filter removes it again. Pages like an open album, the tag editor or the converter have an arrow at the start of the bar that takes you back.

**Albums** shows a grid of covers that you can sort by recently added, artist, album, year, most played, rating or recently played. **Random albums** at the top rolls the dice for you. **Artists** shows tiles with a cover for each artist; a click shows their albums sorted by year (oldest first), until you pick another sort order. Choose how large the album and artist tiles are under **Tile size** in the bar (small, medium, large, extra large); the browser remembers your choice. **Tracks** is a table you sort by clicking the column headers.

Click an album to open it. At the top are the cover, title, artist, year, number of tracks and total length, and below them the tracks. **Play** starts the album, **Shuffle** plays it in random order, **Add to queue** adds it to the end, **Add to playlist** puts it on a playlist.

![An album with its track list](images/music-album.png)

**Available offline** in an album's header keeps it on this device for listening without a connection, see [On the go](12-mobile.html#offline-reading).

### Context menus and selection

A right click (a long press on a phone) on an album tile, the cover in an album's header, a track or an entry of the queue opens a menu with the matching actions:

| Where | Actions |
|---|---|
| Album (tile, cover, album in the queue) | **Play album**, **Convert album...**, **Edit tags...**, in the queue **Expand or collapse**; below them **Shuffle**, **Add to queue**, **Add to playlist**, **Show in folder**, **Save cover as ...**; in the queue last **Remove album from queue** |
| Track (album, track table, playlist, queue) | **Play**, **Convert...**, **Edit tags...**; below them **Add to queue**, **Add to playlist**, **Open album**, **Show in folder**; in the queue and in playlists last **Remove** |

The top entries are named and ordered as in FerrumKix.

<kbd>Ctrl</kbd> and click selects several tracks, <kbd>Shift</kbd> and click a range, <kbd>Ctrl</kbd>+<kbd>A</kbd> all of them; <kbd>Esc</kbd> clears the selection. The menu then applies to the whole selection, and **Edit tags...** and **Convert...** in an album's header also take only the selected tracks. In the queue <kbd>Del</kbd> removes the selected tracks. On the music page the <kbd>Space</kbd> bar starts and pauses playback.

![Context menu on two selected tracks](images/music-menu.png)

FerrumCloud recognizes albums with several discs by subfolders like "CD1", "CD 2" or "Disc 3": they belong to the album above them, and the track list shows a heading for each disc.

## The player

As soon as music is playing, the player bar sits at the bottom of every page. It keeps playing while you switch to files, mail or calendar. The media keys on your keyboard, the lock screen of your phone and the controls of your operating system work as well.

![The player in full view with the queue](images/music-player.png)

Besides play, pause, previous and next track and the volume, you'll find:

| Button | What it does |
|---|---|
| **Shuffle** | Plays the queue in random order |
| **Repeat** | Off, all, or this track |
| **Loudness levelling (ReplayGain)** | Evens out volume using the tags: automatic, by track, by album or not at all |
| **Full view** | Large cover with details on the left, the queue on the right |
| **Mini player** | A small window that floats above all other windows (where the browser supports it), otherwise in a corner of the page |

In the **Queue** you drag tracks to a new place, remove them or untick **Play this**: unticked tracks stay in the list but are skipped. **Save as playlist** turns the queue into a playlist.

Tracks flow into each other without gaps. If a track breaks off in the middle, because the Wi-Fi dropped out for a moment for example, the player reloads it at the same spot instead of skipping to the next one.

FerrumCloud remembers your queue and position for your account. Next time, even on another device, the bar offers **Resume**; it never starts playing on its own. On the music page the bar is always there. On other pages it appears as soon as music plays and disappears again after 15 minutes without music, so a merely remembered queue does not show it there.

### Formats

What your browser can play itself, such as MP3, FLAC, Ogg, Opus and AAC, it gets directly. Other formats like WMA, APE, WavPack, DSF or Musepack are converted by the server while they play. That takes a moment the first time; afterwards the converted version is kept ready for a while.

## Ratings and favorites

You can rate tracks and albums with one to five stars and mark them as a favorite with a heart: in track lists, in an album's header, in the player bar and in the full view. In the full view you can also rate the current track with the keys <kbd>1</kbd> to <kbd>5</kbd>; <kbd>0</kbd> removes the rating.

FerrumCloud also counts how often you have listened to a track. A track counts as played once you've heard at least half of it or four minutes; skipping ahead doesn't count. That's where **Most played** and **Recently played** come from. Ratings and counts are private.

## Playlists

Under **Playlists**, **New playlist** creates a playlist. Add tracks and albums with **Add to playlist**, or save the queue. A playlist can be renamed, **Export as M3U** saves it, and you can delete it; **Import M3U** reads an existing list. Deleting a playlist of course leaves the music files alone.

## Editing tags

**Edit tags...** in an album's header, in the music context menus or in the context menu of your files opens the **Edit tags** page for an album, any selection of tracks (also from several albums) or a single file. It is laid out like the tag area in FerrumKix and behaves the same way. MP3, FLAC, Ogg Vorbis, Opus and M4A can be edited; other files of the selection are left out. Writing needs write permission on the file.

![The Edit tags page](images/music-tags.png)

- At the top are **Artist** and **Album artist**, **Album**, then **Year**, **Album sort order**, **Genre** and **Disc number**. They apply to all selected tracks. Below, under **Titles and track numbers**, each track has its number and title.
- The fields show what the first track contains. Whatever is missing there is prefilled: **Artist** and **Album** with the folder name, a title with the file name. If any track number is missing, the tracks are sorted by file name and numbered.
- If the tracks carry different disc numbers, **Disc number** stays empty and each file keeps its own until you enter a number.
- **Album artist** follows the artist and **Album sort order** the year as long as this is switched on in the tag settings (default). Track numbers have leading zeros (01 up to 99 tracks, 001 from 100); a number you type gets them when you leave the field.
- **Genre** offers your genre presets and completes as you type; a value of your own still works.
- The line above the fields shows the number of files and the size of the cover and reports what happens.

**Apply changes** rewrites each file, in the file itself, without a copy in the trash. With **Remove remaining tags on saving** switched on (default), only what the editor writes is kept, and of several pictures only the first. Afterwards each file gets the name from the **File name when tagging** pattern (default `%artist% - %track% - %title%`). If that name is taken, the file keeps its name, still has the new tags, and the line at the top says **Target file already exists**.

The arrow at the start of the bar at the top takes you back, the gear on the right of the bar to the tag settings.

### Cover

On the left, **Cover for tagging** shows the picture of the first track, with album, artist, number of tracks and the size of the picture below it, for a small one with the note **smaller than 800 px**.

- **Choose cover ...** takes a picture from your computer.
- Drag a picture onto the column: from your computer, from your files or from another browser tab (the server fetches that one, only from public addresses and only real images). While you drag, the column invites you with **Drop image here**.
- **Search cover online ...** searches MusicBrainz for the album artist (otherwise the artist) and album from the form. If several albums match, FerrumCloud asks **Which album is it?**.
- A right click on the picture offers **Choose cover ...**, **Search cover online ...** and **Save cover as ...**.

A new cover is written only with **Apply changes**: brought to the edge length you set (default 800 pixels, never enlarged) and saved as JPEG; it replaces all pictures in the file.

### Tag settings

The **Tag settings** page under **Tools** (or the gear in the tag editor and the converter) has the same sections and fields as the FerrumKix settings. Every change takes effect at once.

| Section | Setting | Default |
|---|---|---|
| Tags | Cover art: edge length | 800 pixels (64 to 3000) |
| Tags | Match album artist to artist | on |
| Tags | Match album sort order to year | on |
| Tags | Remove remaining tags on saving | on |
| Tags | Pad track number with zeros | on |
| Tags | File name when tagging | `%artist% - %track% - %title%` |
| Tags | Genre presets | empty, one genre per line |
| Audio converter | Default format | MP3 |
| Audio converter | MP3 bitrate | 192 kbit/s |
| Audio converter | Variable bitrate (VBR) | off |
| Audio converter | File name when converting | `%track% - %artist% - %title%` |
| Audio converter | Pad track number with zeros | on |

Placeholders for file names are `%artist%`, `%albumartist%`, `%album%`, `%title%`, `%track%`, `%totaltracks%`, `%disc%`, `%year%` and `%genre%`. Under each pattern an **Example** shows what a file will be called. An empty field restores the default.

![The tag settings](images/music-tagprefs.png)

## Converting

**Convert album...** or **Convert...** in an album's header or in the context menus opens the **Convert audio** page, laid out like the converter in FerrumKix. At the top are the tracks grouped by folder, with check boxes (an unchecked track is left out), the file details and on the right the state (**Waiting**, **Converting**, **Done**). Below you choose:

- **Output format**: MP3, FLAC or Ogg.
- **MP3 quality**: **CBR** or **VBR** and 128, 192, 256 or 320. VBR becomes V0 (from 256), V2 (from 192) or V4; Ogg also follows the bitrate (q7, q5, q3), FLAC compresses at level 8.
- **Output**: the folder of the first track is suggested; **...** picks another one.
- **One output per track**, **Merge entire selection** or **Merge each folder**. Merged files are named after the album.

![The Convert audio page](images/music-convert.png)

**Start conversion** converts the tracks one after another, sorted by disc and number; the status line at the bottom shows what is being worked on, and **Cancel** stops. Names come from the **File name when converting** pattern. Tags are carried over, the cover is not. If target files already exist, FerrumCloud asks once **Overwrite existing files?**; **Overwrite all** replaces them in the file itself, otherwise nothing happens. The same format in a source folder is not possible. The first error ends the run. Whatever is finished goes straight into the queue.

Unlike FerrumKix, a conversion keeps running on the server when you leave the page. The bell reports the end, and under **Tools** and **Conversions** you find all runs of the last 24 hours; a click opens one again in the converter.

## Lyrion

If you have a Lyrion Media Server at home, add it in the side bar of Music: with the gear in the **Lyrion** section and **Add Lyrion server**. Enter a **Name** and the **Address** with port, such as `http://nas:9002`, plus user and password if the server asks for one. **Test connection** shows how many albums and players the server has.

The server then appears as an entry of its own. You browse its albums, filter by **Favorites** or artist and play albums in the browser. The star sets or removes favorites on the server. **Refresh library** lets the server look for new files.

### Playing on a Lyrion player

Under **Play on**, choose a player of the Lyrion server instead of **This browser**. FerrumCloud's player then becomes a remote control: play, pause, choosing tracks, volume, shuffle and repeat control the player, and an album from that server starts right there.

### Mirroring favorites

**Mirror favorites** copies every track of your favorite albums into a folder of your files, for your phone or for the road. Beforehand FerrumCloud shows what will be loaded and what can go from an earlier mirror because it's no longer a favorite. Only files that an earlier mirror created itself are removed; other files in the folder always stay.
