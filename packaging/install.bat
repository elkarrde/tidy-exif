@echo off
rem SPDX-License-Identifier: MPL-2.0
rem
rem tidy-exif - install
rem
rem A convenience wrapper: the install itself lives in tidy-exifw.exe, which
rem does the same when you run "tidy-exifw.exe -install" or answer Yes the
rem first time you open it. It will:
rem   - copy the app to %%LOCALAPPDATA%%\Programs\tidy-exif
rem   - add "Remove vendor metadata (tidy-exif)" to the right-click menu of
rem     .jpg / .jpeg files and of folders
rem   - add a Send To entry and a tidy-exif folder to the Start menu
rem   - list tidy-exif in Settings > Apps > Installed apps
rem
rem Nothing is written outside your own user account, so no administrator
rem rights are needed. Once it has run you can delete this folder.

start "" "%~dp0tidy-exifw.exe" -install
