# Unreleased

## Fixed

- A named pipe that replaces a file right after `cdd` checked it no longer hangs the run: the opened file is checked again before it is read. (#77)
