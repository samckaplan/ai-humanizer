#!/usr/bin/env python3
"""Relocated native-app LaunchServices smoke; default HF setup, no inference."""
import json
import os
import pathlib
import subprocess
import sys
import tempfile
import time
import urllib.request

source = pathlib.Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(prefix='humanizer install check ') as work:
    root = pathlib.Path(work)
    app = root / 'Applications' / 'Humanizer.app'
    app.parent.mkdir()
    subprocess.run(['ditto', str(source), str(app)], check=True)
    subprocess.run(['codesign', '--verify', '--deep', '--strict', str(app)], check=True)
    profile = root / 'isolated profile'
    profile.mkdir()
    service = profile / 'service'
    service.mkdir()
    (service / 'settings.json').write_text(json.dumps({'auto_update_check': False}))
    subprocess.run(['open', '-g', '-n', '--env', f'HUMANIZER_DESKTOP_DATA_DIR={profile}',
                    '--env', 'HUMANIZER_HEADLESS=1', '--env', 'OPENROUTER_API_KEY=',
                    str(app)], check=True)
    instance = None
    desktop_pid = None
    try:
        for _ in range(80):
            try:
                instance = json.loads((service / 'instance.json').read_text())
                with urllib.request.urlopen(f'http://127.0.0.1:{instance["port"]}/app/status', timeout=1) as response:
                    status = json.load(response)
                if status['phase'] == 'setup':
                    break
            except (OSError, ValueError):
                pass
            time.sleep(.1)
        else:
            raise AssertionError('Relocated application did not start')
        assert not status['external']['enabled'] and not instance.get('engine_pid'), 'Unexpected engine'
        desktop_pid = int(subprocess.check_output(['ps', '-o', 'ppid=', '-p', str(instance['pid'])], text=True).strip())
        assert not list(profile.rglob('*.gguf')), 'Unexpected model files'
        print(json.dumps({'relocated_app': True, 'path_with_spaces': True, 'launch_services': True,
                          'native_app': True, 'default_hf_setup': True, 'model_processes': 0, 'version': status['version']}))
    finally:
        if instance:
            request = urllib.request.Request(f'http://127.0.0.1:{instance["port"]}/app/quit', b'{}',
                                             {'X-Humanizer': '1', 'Content-Type': 'application/json'})
            with urllib.request.urlopen(request, timeout=3):
                pass
            for _ in range(40):
                if not (service / 'instance.json').exists():
                    break
                time.sleep(.1)
            if desktop_pid:
                for _ in range(150):
                    try:
                        os.kill(desktop_pid, 0)
                    except ProcessLookupError:
                        break
                    time.sleep(.1)
                else:
                    raise AssertionError('Native desktop process did not exit')
