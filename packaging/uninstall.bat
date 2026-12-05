@echo off
rem SPDX-License-Identifier: MPL-2.0
rem
rem tidy-exif - uninstall
rem
rem The same wrapper in reverse: removes the right-click entries, the Send To
rem and Start-menu entries, the Settings > Apps entry, and the copy of the app
rem in %%LOCALAPPDATA%%\Programs\tidy-exif. The same uninstall is in the Start
rem menu and in Settings > Apps > Installed apps > tidy-exif.

start "" "%~dp0tidy-exifw.exe" -uninstall
