# Changelog

Notable changes of the OpenVidu fork of `egress`, which is versioned in lockstep with OpenVidu.
The changes of the upstream project are listed in its GitHub releases.

## [Unreleased]

### Changed

- The image builds the Room Composite templates from this repository's `template-default` instead of taking upstream's
  `livekit/egress-templates` image, so OpenVidu's changes to the default template ship with it.

### Improved

- The default template asks for each camera at the size it draws it, so recording no longer makes every participant publish their 720p layer.
  It was in the 3.10.0 sources, but not in its image, which still took upstream's templates.
- The first egress of a new container starts as fast as the following ones. GStreamer keeps its plugin registry in the home directory,
  which a new container or volume lacks, so the first egress had to load every plugin to build it: 0.7 seconds from a fast disk with
  nothing cached, close to 2 seconds on our CI runners and more from a slower disk, during which the tracks it had subscribed to
  waited to be read. The container now builds the registry when it starts, before the service takes requests.
- The first Room Composite or Web Egress of a container starts as fast as the following ones. Since 3.10.0 the container reads Chrome's
  files into memory in the background when it starts, but a Chrome window needs about 100 MB of other files too, which the first of
  these egresses read from disk while it started: 2 seconds more behind a disk that gives 45 MB/s. The container now also opens a
  Chrome window in the background, on a display of its own, and closes it 2 seconds later. That Chrome resolves no host name, so it
  makes no request to the network.

### Fixed

- An egress that records the tracks themselves (Participant Egress, an audio-only Room Composite, an egress of selected media) no longer
  starts 3 seconds late and without the first 0.8 seconds of its tracks. It subscribes to its tracks while it connects to the Room, and a
  track subscribed before the connection was complete was not counted, so the egress waited 3 seconds for it and then dropped the
  packets that had waited too long. It happened with the mediasoup engine, whose media arrives within milliseconds of the connection:
  to about one of these egresses in ten in our tests.

## 3.10.0

### Added

- A stream url can carry a tag, `#ov-stream-tag=<tag>`, which the egress reports after the redacted url
  of the stream and never sends to the RTMP server.

### Fixed

- Room Composite and Web Egress no longer fails with "websocket url timeout reached" when chrome takes more than 20 s to start, as its first launch can on a slow or busy disk: it now gets 60 s.
- The first Room Composite / Web Egress after the egress starts no longer has to read chrome from disk: the container reads it into the page cache in the background shortly after startup.

## 3.9.0

### Fixed

- Chrome no longer contacts Google services in the background.
