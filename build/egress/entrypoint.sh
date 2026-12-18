#!/usr/bin/env bash
# Copyright 2023 LiveKit, Inc.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -euo pipefail

# BEGIN OPENVIDU BLOCK
# Backup EG_* folders before cleaning tmp
mkdir -p /home/egress/backup_storage || true
if [ -d /home/egress/tmp ]; then
    find /home/egress/tmp -maxdepth 1 -type d -name 'EG_*' -exec cp -r {} /home/egress/backup_storage/ \; 2>/dev/null || true
fi

# Warm up the first web egress in the background, at the lowest CPU and I/O priority, 5 s after the start so that it does not slow
# down the egress's own startup. It reads chrome into the page cache: its first launch then reads ~10 MB from disk instead of
# ~200 MB, which on a slow or busy disk takes ~20 s. Then it opens a Chrome window on an X display of its own, as a web egress
# does, and the page closes it after 2 s: a window needs more than chrome's own files, and without it the first web egress read
# 110 MB more from disk than the next ones (13 MB with it), which at 45 MB/s made it start in 5.2 s instead of 3.2 s. That Chrome
# resolves no host name, so it sends nothing to the network. The subshell leaves it all to tini, which reaps it.
openvidu_warm_up_web_egress() {
    sleep 5
    nice -n 19 ionice -c3 find /opt/google/chrome -type f -exec cat {} + > /dev/null || true

    # the displays of the web egresses are :10 and up
    local display=:9 dir xvfb
    rm -f /tmp/.X9-lock
    nice -n 19 Xvfb $display -screen 0 1920x1080x24 -ac -nolisten tcp -nolisten unix &
    xvfb=$!
    sleep 1
    if kill -0 $xvfb; then
        dir=$(mktemp -d)
        TMPDIR=$dir nice -n 19 ionice -c3 timeout -s KILL 30 google-chrome --display=$display --user-data-dir="$dir" --no-sandbox --kiosk \
            --disable-gpu --disable-dev-shm-usage --no-first-run --no-default-browser-check --disable-background-networking \
            --disable-component-update --host-resolver-rules='MAP * ~NOTFOUND' \
            'data:text/html,<p>warm-up</p><script>setTimeout(function(){window.close()},2000)</script>' || true
        rm -rf "$dir" || true
        kill $xvfb || true
    fi
}
if [ -d /opt/google/chrome ]; then
    (openvidu_warm_up_web_egress > /dev/null 2>&1 &)
fi

# Build GStreamer's plugin registry before the service takes requests. It is kept in the home directory, which a new container
# or volume lacks, and the first egress then loads every plugin to build it while the packets of its tracks wait to be read:
# 0.7 s from a fast disk with nothing cached, 1.6 to 1.8 s on a CI runner and more from a slower disk. It takes 20 ms when the
# registry is there and up to date.
gst-inspect-1.0 > /dev/null 2>&1 || true
# END OPENVIDU BLOCK

# Clean out tmp
rm -rf /home/egress/tmp/*

# Adjust max open file
ulimit -n 65536 || true

# Start pulseaudio
rm -rf /var/run/pulse /var/lib/pulse /home/egress/.config/pulse /home/egress/.cache/xdgr/pulse
pulseaudio -D --verbose --exit-idle-time=-1 --disallow-exit > /dev/null 2>&1

# Run egress service
exec egress
