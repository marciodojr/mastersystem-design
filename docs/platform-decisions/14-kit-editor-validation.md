# M14 desktop validation baseline

Use Ubuntu 26.04.1 LTS amd64 for initial native acceptance. The planning shell observed the host release, x86_64, and a Wayland session with X11 display available. The [existing Ubuntu decision](ubuntu-desktop.md) documents this repository's graphics/audio prerequisites and earlier emulator observations. Use the current Go module and Ebitengine pin for the editors. Confirm prerequisites and actual graphics and audio backends at implementation time.

Use a local interactive desktop for acceptance. First try the inherited environment. If startup fails on the previously documented hybrid graphics host, record the failure and test the existing host-specific XWayland workaround. Record the tested environment and outcome per executable.

Build each editor and verify interactive editing, preview, save/reopen, export, and clean exit. For sound, also verify audible preview on an available output device and record the device/backend. Run asset codec and build tests without a desktop. Record Windows and other desktop environments as unverified until they have native evidence. M14 establishes the test target and procedure. Editor execution is part of M16 and M17.
