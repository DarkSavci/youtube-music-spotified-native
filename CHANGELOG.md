# Changelog

Every release of Youtube Music Spotified Native, newest first.

## Unreleased

### Faster

- The desktop app starts over a second sooner where yt-dlp is installed: it is found instead of run to see that it is there

### Fixed

- The native resolver works with the current YouTube player again: it no longer fails every track with `addOnDisposeCallback is not a function` and falls back to yt-dlp, so uncached tracks start in well under a second instead of several

## 0.7.2 — 2026-11-19

### New

- Liked Music can be listed oldest first, on the desktop and Android: the first song you liked at the top, and played from there

### Fixed

- Listen Together no longer goes silent with the progress bar stuck until you pause and play again
- A player that stalls in a room is brought back in step with it by itself
- A song played again after it reached its end, as repeat one does, no longer shows as unavailable
- A stream that stops answering is asked for again after 30 seconds, instead of leaving the music silent

## 0.7.1 — 2026-11-08

### Better signing in

- Signing in says what will happen before a browser window opens, and stays with you until you are in
- A sign-in can be cancelled, put away and brought back, and on Windows its browser window brought to the front
- When it fails it says why in plain words, with Try again
- A sign-in YouTube Music will not accept is no longer kept as if it worked
- The browser window closes by itself on Windows without needing PowerShell
- Works with Brave on Windows and with Chromium installed as a snap on Linux

### Fixed

- Web pages open in your browser can no longer reach the app's playback service or read your library through it
- Clear queue keeps autoplay from adding songs even after the app restarts
- Linux: the app no longer crashes on start where libxkbcommon-x11 is missing; it uses Wayland, or says what to install

### Fixed on Android

- A song chosen from search results starts its radio, instead of playing the results in order
- Downloads keep going with the app in the background
- A podcast's big Play button resumes where you left off

## 0.7.0 — 2026-11-08

### New: sound quality

- Settings has a Sound quality section with presets: Untouched, Best quality, Balanced and Data saver
- See what is playing and how it reaches your device: the format, its bitrate, your device's rate, and anything on the way that costs quality
- Headphone correction: search about nine thousand headphones measured for AutoEQ and make yours sound neutral, with or without the equalizer
- Exclusive output on Windows takes the sound device for the app alone, bypassing Windows' mixer and sound effects
- Level whole albums: songs from one album in a row are turned down together, so quiet tracks stay quiet
- Choose the stream quality: High, or Standard to use less data

### Better sound

- Opus is chosen over AAC wherever it is as good, so most songs play at 48 kHz without being resampled
- Gapless to the frame: the silence at the start of AAC songs and the padding at the end of every song are gone
- Songs of one album that follow each other no longer crossfade
- Nothing changes the sound when nothing is meant to: at full volume with every effect off, songs reach the device exactly as decoded
- A much cleaner resampler, which no longer dulls everything above 17 kHz
- Loud songs are held under full scale without pumping, and quiet detail survives on 16-bit devices
- The level no longer drops a few seconds into a song when normalisation is on

### Fixed on Android

- The system equalizer no longer runs with every band flat

### New on macOS and Linux

- The desktop app on both, from the same release: an updater, sign-in, the tray, MilkDrop and music videos

## 0.6.0 — 2026-10-30

### Fixed on Android

- Songs no longer start again about six seconds in after a crossfade
- Music plays at full volume: every song was ten decibels too quiet
- Removing the song that is playing starts the next from its beginning, not at the same point
- Sideways swipes across a row no longer count as a tap
- A tap on the home screen widget plays when the app is closed, and the Recently played widget plays the song you chose
- A call, an unplugged headset or the sleep timer now pauses only this phone in a Listen Together room, and the room carries on
- A song that failed to load, or a core that restarted, no longer leaves the player showing "playing" in silence
- Lyrics stay readable on pale covers

### New on Android

- Now Playing is a sheet that follows your finger: swipe down to close it, and swipe covers to change songs
- The queue: drag by the handle, swipe to remove with Undo, Clear, and what has played
- Pull to refresh, and a second tap on a tab goes back to its top
- Copy a song, album or artist's link for YouTube Music, Spotify, Apple Music or Deezer
- Block songs, artists and albums; folders; Unpin; save albums and playlists to your library; select several songs at once; rename playlists
- Search suggestions and recent searches, and a search within your library
- Volume level, volume boost and bass; a visualizer; choose where the sound plays
- Lyrics highlight only what is being sung, have their own controls, and stop following while you scroll them
- Downloads show progress, can be paused and retried, and wait for Wi-Fi if you ask
- Settings have a search, and a problem report or log can be sent with private details removed
- Listen Together invite links, a simpler start page and pictures beside queued songs
- A playlist widget, resizable widgets, and shortcuts to your last playlists
- Landscape layouts, a yearly recap shared as images, and a new look for the search field and the downloaded mark

### Changed on Android

- Audio quality on mobile data now starts at Highest
- Music videos are left out of shelves, as on the desktop. A chip on Search brings them back

### Fixed on the desktop and Android

- A seek is only made when asked for, so a late position report cannot pull a song back
- A Listen Together listener a little over a second out of step is now put right
- Writes to your library can no longer be sent from a web page

## 0.5.0 — 2026-10-29

### New

- An app for Android phones, released with this one: your library, search, the queue, lyrics, offline songs, the media notification and lock screen, Android Auto and watches. Install `spotified-0.5.0-android-arm64-v8a.apk` on a phone (`-universal` if that one will not install); it updates itself from here on

### Faster

- Songs start in about a fifth of a second for Premium accounts
- Without Premium, songs start sooner: each song is looked up once, not two or three times

### Fixed

- A song whose link was brand new could be looked up again, and sometimes skipped, because YouTube refuses a new link for its first moments
- A song skipped before it started could be counted as one that failed to play

## 0.4.9 — 2026-10-27

### New

- Songs being dragged are shown on a card with their cover, title and artist, or how many there are. Over a playlist or the queue, it says what letting go there will do
- The rows a drag was picked up from fade until it is let go, and a song being moved in the queue follows the pointer on the same card

## 0.4.8 — 2026-10-27

### New

- Share opens a menu of links: the YouTube Music link, which a click on Share still copies, and the same song, album or artist on Spotify, Apple Music and Deezer. A right click on the share button of the player bar or the full screen player offers the same
- Paste a Spotify, Apple Music, Deezer or SoundCloud link into search to find it on YouTube Music
- Listen Together is redesigned to look like the rest of the app: a room opens as an album's page does, with the song playing, the room's name, its PIN and its queue
- Songs that have already played can be dragged to another place in the queue
- The lyrics' expand button gives them the whole window instead of the whole screen
- The square and wide mini players show the lyrics in place of the cover when the lyrics are on
- The mouse's back and forward buttons go back and forward
- Lyrics that could not be loaded say so in words, with a Try again button

### Fixed

- A song whose connection dropped partway through was skipped; it now carries on from where it got to
- A song could be skipped just after the sound device changed
- The mini player's lyrics had dark bands above and below them
- Hovering the lyrics showed a text cursor
- An error toast's icon covered the start of its message
- A Listen Together server that never answered left the page on "Connecting…"
- When a Listen Together room ended, or a guest left it, the guest's own queue was replaced by the room's; a guest now keeps the song that is playing and then their own queue
- Lyrics that failed, and the report to YouTube of what is playing, were asked for again several times a second
- The log missed crashes of the playback service and requests that never reached it, and was crowded with the decoder's "skipped 4 bytes of junk"

## 0.4.7 — 2026-10-05

### New

- Winamp skins for the mini player: drop a classic skin (.wsz) on the window, or add one in Settings under Appearance, and the mini player wears it, with Winamp's equalizer and playlist under it, its shade modes, the spectrum analyser and oscilloscope, a balance slider and sizes from 1x to 4x
- Modern Winamp skins (.wal) are drawn as they rest: the main window with its buttons, sliders and text working, cut to the skin's shape. Their scripts are not run, so nothing slides out or animates
- MilkDrop: the music drawn by MilkDrop's presets in a window of its own, opened from Settings or a skin's menu. Settings fetches the presets, since none come with the app
- Choose the sound device the music plays through, in Settings

### Fixed

- In a narrow window the buttons of some Settings rows were drawn over their descriptions

## 0.4.6 — 2026-10-05

### New

- Blocking an album blocks every song on it, so its songs are skipped on Home and in search results too, where a song does not say what album it is on
- In a Listen Together room the player bar names the album, and the song, its artists and its album lead to their pages and have their menus

### Fixed

- Pressing play on a paused song that was blocked played it; it now moves on to the next song
- A blocked song played by itself was cut off once its radio arrived
- A queue that ended in blocked songs stopped, where it now carries on with a radio
- A blocked artist's own mix failed to start
- Picking a blocked song at the end of a list played it
- Removing the song that plays could land on a blocked one
- A gap in the middle of the "Show music videos" description

## 0.4.5 — 2026-10-04

### New

- Block a song, an artist or an album from its right-click menu, or from the "…" menu on an album's or an artist's page: the queue steps over what is blocked, radios leave it out, and it is shown dimmed. Everything blocked is listed in Settings, each with a button to unblock it
- The player bar names the album after the artists, as a link to it
- A right click on the playing song's title, on one of its artists or on its album brings that one's menu

## 0.4.4 — 2026-10-04

### New

- A new equalizer, opened from the player bar, the queue or Settings: the real response drawn as a curve with the sliders on it, a preamp, "Prevent clipping", sixteen presets and your own saved ones. A band set to +6 now measures +6, and moving a slider no longer clicks

### Fixed

- The visualizer ran about a quarter of a second ahead of the music: it drew sound as it was queued, not as it was heard

## 0.4.3 — 2026-10-04

### New

- Music videos: a song that has one can be switched to its video, shown above the page, in the full-screen player and in the mini player, kept in step with the sound at any speed. "Show music videos" in Settings decides whether videos appear among songs, and a Listen Together room can follow each other's choice

### Fixed

- The cover in the mini player turned into the placeholder while the window was being resized

## 0.4.2 — 2026-10-04

### New

- Menus worth right-clicking: an icon on every entry, a highlight under the pointer, submenus, and the arrow keys
- Every artist of a song is a link of its own
- Text can be selected and copied in What's new, About, lyrics and error messages
- The mini player has the speed button; Listen Together offers "Retry playback" and tells the room when you close the app
- Your listening shows time listened; the sidebar's grid and rail play from the cover; the account menu shows profile pictures
- A downloaded update installs when you quit, and Windows tells you about it
- Each channel of an account keeps its own history, and recent searches are kept per account
- A dark tray menu, and log files named by date

### Fixed

- Titles with Japanese, Chinese, Korean, Arabic and other scripts, symbols or emoji showed as boxes
- An artist joined to another by "&" was sometimes dropped from a song

## 0.4.1 — 2026-10-04

### New

- Move from the old app: every account's sign-in, your listening history, folders and pins, cached songs and preferences come across from the Electron app, from Settings or the offer on first start. It only reads the old app, never double-counts a play, and can be run again to pick up what is new

## 0.4.0 — 2026-10-04

### New

- The look of the Electron app: its neutral greys are the dark theme (the blue-tinted one is kept as the "midnight" theme), the sidebar is Your Library alone and collapses to a rail of covers or widens over the page, with a grid view and the Recently added and Creator sorts
- The top bar has a Home button beside the search field, with What's new, Listen Together, Settings and the account at the right
- Home has mood chips, cards that fill the row, and more shelves as you scroll
- Albums, playlists and artists have the big header, a Play button with a "…" menu (queue, play next, add all to a playlist, share), and for artists Shuffle, Radio and Follow; hearts and "…" always show on rows
- Search finds Videos, Podcasts and Episodes too, shows a Songs table, and lets a recent search be removed; a song card starts a radio from that song
- An album's About, an artist's whole song list (Popular, Newest, By album), and long playlists that load as you scroll
- Playback speed from 0.5× to 3× with the pitch kept, volume boost to 200%, the mouse wheel on the volume, a Quiet / Normal / Loud level, and time remaining on a click
- A full-screen player on F
- Settings for autoplay, gapless playback, resuming on launch, sending listening to YouTube, the cache size, reduced motion, continuing from YouTube Music, and resetting preferences
- The Electron app's keyboard shortcuts
- Your listening: summary tiles, four periods, a lookup with plays per month, On repeat and Top albums
- Listen Together: saved servers with a connection test, searching inside the room, requests, vote to skip, ready check, roles, room settings, join approval, history and activity, saving the history as a playlist, and choosing the next leader
- Several Google accounts, switched from the account menu
- A flyout from the tray icon, buttons on the taskbar thumbnail, a daily yt-dlp update, and a problem report that can be saved from Settings
- What's new opens over the page, and an update says so in a toast

### Changed

- Crossfade starts at 6 seconds on a new profile
- Left and Right seek 5 seconds

### Fixed

- The top result of a search sometimes showed the cover of one of its songs

## 0.3.2 — 2026-10-04

### New

- Browse all is the search page with nothing typed, as in the Electron app: tiles for Discover, Charts, New releases and every mood and genre, each with a cover from its page tipped into the corner

## 0.3.1 — 2026-10-04

### Fixed

- The mini player could not be resized: a press on its edge moved it instead

## 0.3.0 — 2026-10-04

### New

- The mini player is a window of its own, kept on top, as in the Electron app: a strip, the cover with controls under the pointer, cover beside controls, or tall with the queue or lyrics, by its size
- Themes: follow the system, light, dark, or any JSON theme in the themes folder; six well-known palettes come with it, and the mini player wears the same one
- Browse all, from the button in the search field: new albums, top songs and trending with their covers, then moods and genres
- A better account menu, with who is signed in and a way to sign in or out
- A better Listen Together page

### Fixed

- Songs that arrive as Opus showed no length and could not be sought; crossfade never started on them either
- A narrow window with the lyrics or queue open squeezed the page; the sidebar now steps aside first
- The search field in the library is a proper field
- The core's warnings are kept in every log

## 0.2.1 — 2026-10-04

### New

- Listen Together: a shared queue with friends through a relay you choose, joined with a PIN
- The app draws its own title bar, with the search field in it; the system's can be brought back in Settings
- Panels are rounded cards with a gap between them, as in the Electron app
- The queue shows what has played, takes a click to jump, and can be reordered by dragging; rows can be removed or moved from a right-click menu
- Lyrics sit on the cover's colour with every line bold, and the full view has its own transport
- Updates download in the background and install on restart, and this page says what changed
- The accent is YouTube's red, as in the Electron app
- Crossfade skips the silence at the end of one song and the start of the next

### Fixed

- A crash half a minute after starting an installed copy, when it first looked for an update
- The pointer becomes a hand over anything that can be clicked
- Controls answer the pointer with a fade and a round highlight instead of a jump in colour
- The installer's shortcuts no longer share a name with the Electron app's

## 0.1.0 — 2026-10-03

### New

- The first native build: browsing, search, the library with pins and folders, playback with gapless and crossfade, an equalizer, lyrics, radios, podcasts, listening stats, a visualizer and a mini player
