# ARD - AnotherRemoteDesktop

This is a project currently aimed at allowing for a simple remote desktop experience, with a target in mind of not only screensharing for many, but also remote desktop controls, for example SS Check for Minecraft servers, ecc.

Reliability and quality on top, with an eye on privacy and security.

Everything that can be handled and/or by the server, HAS to be verified by the server, and if possible also the reciever.

ZeroTrust is a neccessity.

## TODOS:
- Implement a socket/stream of some kind to send "actions" (mouse movement, keypresses, ecc), instead of relying on POST requests with a json body..
- Send everything trough a webserver, allowing the clients to connect without knowing each other's IP addresses
- Better cursor interpolation and more reliable keyboard and mouse input is required
- Add an option to move the cursor for the client connected to the one sharing their screen, for gaming support (ex: Minecraft relies on this)
- Allow the switch between mjpeg (higher quality, single frame | current) and h.264 (lower quality, frame difference)
