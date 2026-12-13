#!/usr/bin/env bash
# 组装 Humanizer.app 并打成 .dmg(在 macOS 上跑;CI 用 macos-14 arm64 runner)。
#
#   bash packaging/macos/build_app.sh 0.6.0
#
# 前置:desktop/npm ci + node node_modules/electron/install.js
#
# 签名:
#   - 设了 MACOS_SIGN_IDENTITY("Developer ID Application: ...")→ 正式签名 + hardened runtime;
#     再设 APPLE_ID / APPLE_TEAM_ID / APPLE_APP_PASSWORD → 公证并 staple。
#   - 都没设 → ad-hoc 签名(能跑,但用户第一次打开会被 Gatekeeper 拦,见 README)。
set -euo pipefail
cd "$(dirname "$0")/../.."
VERSION="${1:-0.6.0}"
SHORT_VERSION="${VERSION%%-*}"
BUNDLE_VERSION="${MACOS_BUILD_VERSION:-$SHORT_VERSION}"
[[ "$SHORT_VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Version must start with three numeric components" >&2; exit 1; }
[[ "$BUNDLE_VERSION" =~ ^[0-9]+(\.[0-9]+){0,2}$ ]] || { echo "MACOS_BUILD_VERSION must be numeric" >&2; exit 1; }
DMGBUILD="${HUMANIZER_DMGBUILD:-$(command -v dmgbuild || true)}"
[ -x "$DMGBUILD" ] || { echo "Set HUMANIZER_DMGBUILD to an installed dmgbuild executable" >&2; exit 1; }
BUNDLE_ID="${MACOS_BUNDLE_ID:-io.github.sgaofen.humanizer}"
ELECTRON_APP="${HUMANIZER_ELECTRON_DIST:-$PWD/desktop/node_modules/electron/dist/Electron.app}"
[ -x "$ELECTRON_APP/Contents/MacOS/Electron" ] || { echo "Install pinned desktop Electron or set HUMANIZER_ELECTRON_DIST" >&2; exit 1; }

STAGE=dist/mac
APP="$STAGE/Humanizer.app"
rm -rf "$STAGE"
mkdir -p "$STAGE"
ditto "$ELECTRON_APP" "$APP"
mv "$APP/Contents/MacOS/Electron" "$APP/Contents/MacOS/Humanizer"
rm -f "$APP/Contents/Resources/default_app.asar"
mkdir -p "$APP/Contents/Resources/backend" "$APP/Contents/Resources/app"
cp desktop/main.cjs desktop/policy.cjs desktop/package.json "$APP/Contents/Resources/app/"

echo "· 编译启动器 $VERSION"
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" \
  -o "$APP/Contents/Resources/backend/humanizer-server" .

python3 - "$APP/Contents/Info.plist" "$SHORT_VERSION" "$BUNDLE_VERSION" "$BUNDLE_ID" <<'PYPLIST'
import pathlib,plistlib,sys
p=pathlib.Path(sys.argv[1])
runtime=plistlib.loads(p.read_bytes())
template=pathlib.Path('packaging/macos/Info.plist').read_text().replace('__SHORT_VERSION__',sys.argv[2]).replace('__BUNDLE_VERSION__',sys.argv[3]).replace('__BUNDLE_ID__',sys.argv[4])
runtime.update(plistlib.loads(template.encode()))
runtime.pop('ElectronTeamID',None)
p.write_bytes(plistlib.dumps(runtime))
PYPLIST

echo "· 生成 .icns"
ICONSET="$STAGE/Humanizer.iconset"
mkdir -p "$ICONSET"
SRC=packaging/icon/icon-mac-1024.png
for s in 16 32 128 256 512; do
  sips -z $s $s "$SRC" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
  sips -z $((s*2)) $((s*2)) "$SRC" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/Humanizer.icns"
rm -rf "$ICONSET"

cp ../LICENSE ../NOTICE "$APP/Contents/Resources/"
cp "$(dirname "$ELECTRON_APP")/LICENSE" "$APP/Contents/Resources/Electron-LICENSE"
cp "$(dirname "$ELECTRON_APP")/LICENSES.chromium.html" "$APP/Contents/Resources/LICENSES.chromium.html"
cp "packaging/macos/Read Me First.txt" "$APP/Contents/Resources/Read Me First.txt"

echo "· 签名"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then
  SIGN=(codesign --force --timestamp --options runtime --sign "$MACOS_SIGN_IDENTITY")
else
  SIGN=(codesign --force --sign -)
fi
"${SIGN[@]}" "$APP/Contents/Resources/backend/humanizer-server"
"${SIGN[@]}" --deep --entitlements packaging/macos/entitlements.plist "$APP"
codesign --verify --deep --strict "$APP" && echo "  签名校验通过"

echo "· 打 dmg"
# HFS+ + UDZO is the conventional read-only installer image; dmgbuild writes
# Finder icon view, fixed app → Applications positions, hidden background and .DS_Store.
tiffutil -cathidpicheck packaging/macos/installer/background.png packaging/macos/installer/background@2x.png -out "$STAGE/background.tiff"
python3 - "$APP" "$STAGE/background.tiff" "$STAGE/dmg-settings.json" <<'PYSETTINGS'
import json,pathlib,sys
settings=json.loads(pathlib.Path('packaging/macos/installer/settings.json').read_text())
settings['background']=str(pathlib.Path(sys.argv[2]).resolve())
settings['icon']=str(pathlib.Path(sys.argv[1],'Contents/Resources/Humanizer.icns').resolve())
settings['contents'][0]['path']=str(pathlib.Path(sys.argv[1]).resolve())
pathlib.Path(sys.argv[3]).write_text(json.dumps(settings,indent=2))
PYSETTINGS
DMG="dist/Humanizer-$VERSION-macos-arm64.dmg"
# dmgbuild uses its filesystem setting, equivalent to hdiutil -fs HFS+.
"$DMGBUILD" -s "$STAGE/dmg-settings.json" "Humanizer" "$DMG"
if [ -n "${MACOS_SIGN_IDENTITY:-}" ]; then codesign --force --sign "$MACOS_SIGN_IDENTITY" --timestamp "$DMG"; fi

if [ -n "${MACOS_SIGN_IDENTITY:-}" ] && [ -n "${APPLE_ID:-}" ] && [ -n "${APPLE_TEAM_ID:-}" ] && [ -n "${APPLE_APP_PASSWORD:-}" ]; then
  echo "· 公证"
  xcrun notarytool submit "$DMG" --apple-id "$APPLE_ID" --team-id "$APPLE_TEAM_ID" --password "$APPLE_APP_PASSWORD" --wait
  xcrun stapler staple "$DMG"
fi
python3 packaging/macos/verify_installer.py "$DMG"
ls -lh "$DMG"
