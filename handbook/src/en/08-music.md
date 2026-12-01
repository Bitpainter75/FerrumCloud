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
- under **Tools**: **Music folders** and **Conversions**
- your Lyrion servers, if you have set any up

**Albums** shows a grid of covers that you can sort by recently added, artist, album, year, most played, rating or recently played. **Random albums** at the top rolls the dice for you. **Artists** shows tiles with a cover for each artist; a click shows their albums sorted by year (oldest first), until you pick another sort order. Choose how large the album and artist tiles are under **Tile size** in the bar (small, medium, large, extra large); the browser remembers your choice. **Tracks** is a table you sort by clicking the column headers.

Click an album to open it. At the top are the cover, title, artist, year, number of tracks and total length, and below them the tracks. **Play** starts the album, **Shuffle** plays it in random order, **Add to queue** adds it to the end, **Add to playlist** puts it on a playlist.

![An album with its track list](images/music-album.png)

**Available offline** in an album's header keeps it on this device for listening without a connection, see [On the go](11-mobile.html#offline-reading).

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

**Edit tags** in an album's header or in the context menu of your files opens the tag editor for a whole album or a single file. You need write permission in the folder. MP3, FLAC, Ogg, Opus and M4A can be edited.

- At the top are the album details (album, album artist, year, genre, disc), below them the table of tracks with number, title and artist. Fields that differ between tracks show **(mixed)**.
- **Apply suggestions** fills empty fields from folder and file names, such as a folder "Artist - Album (2001)" or files like "03 - Title".
- On the left you change the **Cover**: drop in a picture, **Upload image**, **From files** or **Search MusicBrainz**. If you like, FerrumCloud also saves it as `cover.jpg` in the folder.
- Under **Clean up** you remove unneeded tags, such as comments or details left by other programs.
- **Write ratings into tags** also stores your stars in the files.

The **Preview** shows exactly what will change beforehand. **Apply changes** writes the files; the old versions go to the trash.

## Converting

**Convert** in an album's header or in the context menu creates files in another format, for a car stereo that can't play FLAC for example. You choose the **Format** (MP3, FLAC, Ogg Vorbis or Opus), **Quality**, **Target folder** and the pattern for the **File name**, with placeholders like `{artist}`, `{album}`, `{track}` and `{title}`. An **Example** shows what the files will be called.

Tags and covers come along. Existing files are never overwritten; with the same name you get "Name (2)". Follow the progress under **Tools** and **Conversions**, and when it's all done the bell lets you know.

## Lyrion

If you have a Lyrion Media Server at home, add it in the side bar of Music: with the gear in the **Lyrion** section and **Add Lyrion server**. Enter a **Name** and the **Address** with port, such as `http://nas:9002`, plus user and password if the server asks for one. **Test connection** shows how many albums and players the server has.

The server then appears as an entry of its own. You browse its albums, filter by **Favorites** or artist and play albums in the browser. The star sets or removes favorites on the server. **Refresh library** lets the server look for new files.

### Playing on a Lyrion player

Under **Play on**, choose a player of the Lyrion server instead of **This browser**. FerrumCloud's player then becomes a remote control: play, pause, choosing tracks, volume, shuffle and repeat control the player, and an album from that server starts right there.

### Mirroring favorites

**Mirror favorites** copies every track of your favorite albums into a folder of your files, for your phone or for the road. Beforehand FerrumCloud shows what will be loaded and what can go from an earlier mirror because it's no longer a favorite. Only files that an earlier mirror created itself are removed; other files in the folder always stay.
