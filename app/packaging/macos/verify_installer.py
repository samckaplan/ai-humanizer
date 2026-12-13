#!/usr/bin/env python3
"""Verify the final image's contents after Finder customization; never launch a model."""
import json
import pathlib
import plistlib
import re
import subprocess
import sys
import tempfile

image = pathlib.Path(sys.argv[1]).resolve()
subprocess.run(['hdiutil', 'verify', str(image)], check=True, stdout=subprocess.DEVNULL)
with tempfile.TemporaryDirectory(prefix='humanizer-image-check-') as mount:
    attached = False
    try:
        subprocess.run(['hdiutil', 'attach', '-readonly', '-nobrowse', '-noautoopen',
                        '-mountpoint', mount, str(image)], check=True, stdout=subprocess.DEVNULL)
        attached = True
        root = pathlib.Path(mount)
        app = root / 'Humanizer.app'
        subprocess.run(['codesign', '--verify', '--deep', '--strict', str(app)], check=True)
        assert (root / '.DS_Store').is_file(), 'Missing Finder layout'
        assert (root / '.background.tiff').is_file(), 'Missing installer background'
        assert (root / 'Applications').is_symlink(), 'Missing Applications drop target'
        assert (root / 'Applications').readlink() == pathlib.Path('/Applications')
        with (app / 'Contents/Info.plist').open('rb') as stream:
            info = plistlib.load(stream)
        for field in ['CFBundleVersion', 'CFBundleShortVersionString']:
            assert re.fullmatch(r'\d+(?:\.\d+){0,2}', info[field]), field
        assert not list(app.rglob('*.gguf')), 'Models must not be bundled'
        assert not list(app.rglob('llama-server')), 'Alternative model runtimes must not be bundled'
        assert not info.get('LSUIElement', False), 'Desktop app must appear in Dock'
        assert (app / 'Contents/Frameworks/Electron Framework.framework').is_dir(), 'Missing native window runtime'
        assert (app / 'Contents/Resources/backend/humanizer-server').is_file(), 'Missing service'
        desktop = app / 'Contents/Resources/app'
        assert json.loads((desktop / 'package.json').read_text())['main'] == 'main.cjs'
        assert (desktop / 'main.cjs').is_file(), 'Missing desktop window entry point'
        for name in ['LICENSE', 'NOTICE', 'Electron-LICENSE', 'LICENSES.chromium.html', 'Read Me First.txt']:
            assert (app / 'Contents/Resources' / name).is_file(), name
        print(json.dumps({'image': image.name, 'integrity': True, 'strict_signature': True,
                          'background': True, 'finder_layout': True, 'numeric_versions': True,
                          'model_weights': 0}))
    finally:
        if attached:
            subprocess.run(['hdiutil', 'detach', mount], check=True, stdout=subprocess.DEVNULL)
