tidy-exif @VERSION@ for Windows
===========================

tidy-exif removes the vendor metadata that photo editors leave in a JPEG: the
editing program's name (XMP CreatorTool, EXIF Software), the edit history and
the document IDs. The picture and every other piece of
metadata (camera, lens, exposure, date, GPS, captions) stay as they are.

Install
-------
Double-click install.bat (or open tidy-exifw.exe and answer Yes). No
administrator rights are needed. You can delete this folder afterwards.

Use
---
- Right-click a folder (or empty space inside one) and choose
  "Remove vendor metadata (tidy-exif)": every JPEG directly in that folder.
- Or select up to 15 JPEG files and choose the same entry.
- More files at once: right-click > Send to > tidy-exif (remove vendor metadata).
- Or open tidy-exif from the Start menu and choose a folder.

On Windows 11 the entry is under "Show more options" (or Shift+right-click).

tidy-exif first lists the files that carry vendor metadata and asks before it
changes anything. Files without it are left alone. No backup copy is made -
if you want one, use the command-line tool with /backup.

Command line
------------
tidy-exif.exe is the command-line tool (it is not installed; run it from this
folder or copy it anywhere on your PATH):

  tidy-exif.exe check /dir C:\Photos
  tidy-exif.exe clean /dir C:\Photos /dry-run
  tidy-exif.exe clean /dir C:\Photos /backup

Remove
------
Settings > Apps > Installed apps > tidy-exif > Uninstall (or uninstall.bat).

Licence: MPL-2.0 (LICENSE.txt). Source: https://github.com/elkarrde/tidy-exif
Site: https://iso3200.org/tidy-exif/
