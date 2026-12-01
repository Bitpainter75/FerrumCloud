---
title: Music
description: Music folders, albums, artists, the player, ratings, playlists, editing tags, converting and Lyrion
---

# Music

In FerrumCloud your music folders become a library of albums, artists and tracks, and a player keeps playing while you move around the app. There's no library to maintain: every folder with music is an album, the details come from the tags of the files, and the cover from the file or a picture in the folder.

Music always plays in the browser on your device. The server only delivers the files.

![Music with album grid and player bar](images/music.png)

## Choosing your music folders

The library only reads folders you choose for it. That way audiobooks, ringtones or soundtracks from videos don't end up among your albums. So the first time you open Music it asks you to **Choose music folders**. Later you'll find the list in the side bar under **Tools** and **Music folders**.

![The music folders dialog](images/music-roots.png)

**Add folder** picks a folder from your files, including all its subfolders. Folders that no longer exist or that you can no longer read stay in the list with a note but don't count.

Under **From the administrator** are folders an administrator has assigned to you, such as the family's shared music collection. **Show** turns each of them on or off for you.

The first time a large collection is read, a bar shows the progress. Albums and tracks appear bit by bit; you can start listening right away.

> **Tip:** You can play music outside your music folders at any time too: with **Play** or **Add to queue** in the context menu of your files, or **Play folder** for folders.

## The library

The side bar of Music offers:

- **Albums**, **Artists**, **Tracks**, **Genres** and **Years**
- under **Discover**: **Recently added**, **Recently played**, **Most played**, **Top rated** and **Favorites**
- your **Playlists**
- under **Tools**: **Music folders**, **Tag settings** and **Conversions**
- your Lyrion servers, if you have set any up

**Albums** shows a grid of covers that you can sort by recently added, artist, album, year, most played, rating or recently played. **Random albums** at the top rolls the dice for you. **Artists** shows tiles with a cover for each artist; a click shows their albums sorted by year (oldest first), until you pick another sort order. Choose how large the album and artist tiles are under **Tile size** in the bar (small, medium, large, extra large); the browser remembers your choice. **Tracks** is a table you sort by clicking the column headers.

Click an album to open it. At the top are the cover, title, artist, year, number of tracks and total length, and below them the tracks. **Play** starts the album, **Shuffle** plays it in random order, **Add to queue** adds it to the end, **Add to playlist** puts it on a playlist.

![An album with its track list](images/music-album.png)

**Available offline** in an album's header keeps it on this device for listening without a connection, see [On the go](11-mobile.html#offline-reading).

### Context menus and selection

A right click (a long press on a phone) on an album tile, the cover in an album's header, a track or an entry of the queue opens a menu with the matching actions:

| Where | Actions |
|---|---|
| Album (tile, cover, album in the queue) | **Play album**, **Shuffle**, **Add to queue**, **Add to playlist**, **Convert album**, **Edit tags**, **Show in folder**, **Save cover as**; in the queue also **Expand or collapse** and **Remove album from queue** |
| Track (album, track table, playlist, queue) | **Play**, **Add to queue**, **Add to playlist**, **Convert**, **Edit tags**, **Open album**, **Show in folder**; in the queue and in playlists also **Remove** |

<kbd>Ctrl</kbd> and click selects several tracks, <kbd>Shift</kbd> and click a range, <kbd>Ctrl</kbd>+<kbd>A</kbd> all of them; <kbd>Esc</kbd> clears the selection. The menu then applies to the whole selection, and **Edit tags** and **Convert** in an album's header also take only the selected tracks. In the queue <kbd>Del</kbd> removes the selected tracks. On the music page the <kbd>Space</kbd> bar starts and pauses playback.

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

FerrumCloud remembers your queue and position for your account. Next time, even on another device, the bar offers **Resume**; it never starts playing on its own. On a phone, a merely remembered queue shows the bar only on the music page; on other pages it appears once you play music in this session.

### Formats

What your browser can play itself, such as MP3, FLAC, Ogg, Opus and AAC, it gets directly. Other formats like WMA, APE, WavPack, DSF or Musepack are converted by the server while they play. That takes a moment the first time; afterwards the converted version is kept ready for a while.

## Ratings and favorites

You can rate tracks and albums with one to five stars and mark them as a favorite with a heart: in track lists, in an album's header, in the player bar and in the full view. In the full view you can also rate the current track with the keys <kbd>1</kbd> to <kbd>5</kbd>; <kbd>0</kbd> removes the rating.

FerrumCloud also counts how often you have listened to a track. A track counts as played once you've heard at least half of it or four minutes; skipping ahead doesn't count. That's where **Most played** and **Recently played** come from. Ratings and counts are private.

## Playlists

Under **Playlists**, **New playlist** creates a playlist. Add tracks and albums with **Add to playlist**, or save the queue. A playlist can be renamed, **Export as M3U** saves it, and you can delete it; **Import M3U** reads an existing list. Deleting a playlist of course leaves the music files alone.

## Editing tags

**Edit tags** in an album's header, in the context menus of the music page or in the context menu of your files opens the tag editor for a whole album, a selection of tracks or a single file. You need write permission in the folder. MP3, FLAC, Ogg, Opus and M4A can be edited. The editor works like the one in FerrumKix, with the same defaults.

- At the top are the album details (artist, album artist, album, year, album sort, genre, total discs and tracks), below them the table of tracks with disc, number, title and artist. Fields that differ between tracks show **(mixed)**.
- Whatever the files are missing is prefilled from folder and file names when the editor opens, such as a folder "Artist - Album (2001)" or files like "03 - Title". It's written only with **Apply changes**. **Apply suggestions** fills empty fields again later.
- **Album artist** follows the artist and **Album sort** follows the year while that's switched on in the tag settings (default). Track numbers show leading zeros (01 for up to 99 tracks, 001 from 100).
- **Genre** completes while you type from your genre presets; your own value still works.
- On the left you change the **Cover**: drag a picture from your computer onto the column, drag one over from another browser tab, paste it with <kbd>Ctrl</kbd>+<kbd>V</kbd>, **Upload image**, **From files** or **Search MusicBrainz**. A right click on the cover offers the same and **Save cover as**. Below the picture you see its size and a note if it's smaller than the configured edge length. When saving, a new cover is scaled to that edge length (default 800 pixels, never enlarged) and written as JPEG. If you like, FerrumCloud also saves it as `cover.jpg` in the folder. Pictures from other tabs are fetched by the server, only from public addresses and only real images.
- **Rename files by pattern** gives the files the name from the pattern after writing, default `%artist% - %track% - %title%`. If a name is taken, the file keeps its name and the message says so.
- Under **Clean up** you remove unneeded tags. With **Remove other tags when saving** switched on (default), every tag except the editor fields is marked; uncheck what should stay.
- **Write ratings into tags** also stores your stars in the files.

![The tag editor](images/music-tags.png)

The **Preview** shows exactly what will change beforehand, new file names included. **Apply changes** writes the files; the old versions go to the trash.

### Tag settings

Under **Tools** and **Tag settings** (or with the gear in the tag editor and in the convert dialog) you set for your account what FerrumKix has in its settings dialog:

| Setting | Default |
|---|---|
| Cover: edge length | 800 pixels (64 to 3000) |
| Cover: JPEG quality | 95 |
| Album artist follows artist | on |
| Album sort follows year | on |
| Remove other tags when saving | on |
| Pad track number with zeros | on |
| Rename files when saving | on |
| File name when tagging | `%artist% - %track% - %title%` |
| Genre presets | empty, one genre per line |
| Converting: default format, bitrate, VBR, mode | MP3, 192 kbit/s, off, one result per track |
| File name when converting | `%track% - %artist% - %title%` |
| Converting: pad track number | on |

Placeholders for file names are `%artist%`, `%albumartist%`, `%album%`, `%title%`, `%track%`, `%totaltracks%`, `%disc%`, `%year%` and `%genre%`. An **Example** shows what a file will be called.

![The tag settings](images/music-tagprefs.png)

## Converting

**Convert** in an album's header or in the context menus (album, one track or a selection) creates files in another format, for a car stereo that can't play FLAC for example. The dialog lists the tracks grouped by folder; a track without a tick is left out. You choose:

- **Format**: MP3, FLAC, Ogg Vorbis or Opus.
- For MP3 **CBR** or **VBR** and the bitrate 128, 192, 256 or 320. VBR becomes V0 (from 256), V2 (from 192) or V4; Ogg Vorbis and Opus follow the bitrate too, FLAC compresses at level 8.
- **Target folder**: the folder of the tracks is suggested.
- **Result**: **One result per track**, **Merge the whole selection** (one file from all tracks) or **Merge per folder**. Merged files are named after the album.
- **File name** with the placeholders of the tag settings, such as `%track% - %artist% - %title%`; `/` creates subfolders.

![Converting with the track list](images/music-convert.png)

The defaults come from the tag settings. Tags and covers come along. If a target file already exists, FerrumCloud asks once before starting whether to overwrite them all; the old versions then go to the trash, otherwise you get "Name (2)". The same format into the same folder as the source isn't possible, as it would hit the source. Follow the progress under **Tools** and **Conversions**; there you can also add finished files to the queue, and when it's all done the bell lets you know.

## Lyrion

If you have a Lyrion Media Server at home, add it in the side bar of Music: with the gear in the **Lyrion** section and **Add Lyrion server**. Enter a **Name** and the **Address** with port, such as `http://nas:9002`, plus user and password if the server asks for one. **Test connection** shows how many albums and players the server has.

The server then appears as an entry of its own. You browse its albums, filter by **Favorites** or artist and play albums in the browser. The star sets or removes favorites on the server. **Refresh library** lets the server look for new files.

### Playing on a Lyrion player

Under **Play on**, choose a player of the Lyrion server instead of **This browser**. FerrumCloud's player then becomes a remote control: play, pause, choosing tracks, volume, shuffle and repeat control the player, and an album from that server starts right there.

### Mirroring favorites

**Mirror favorites** copies every track of your favorite albums into a folder of your files, for your phone or for the road. Beforehand FerrumCloud shows what will be loaded and what can go from an earlier mirror because it's no longer a favorite. Only files that an earlier mirror created itself are removed; other files in the folder always stay.
