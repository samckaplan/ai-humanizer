import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('macOS bundle uses numeric versions and standard install instructions', () => {
 const plist=fs.readFileSync(new URL('../packaging/macos/Info.plist',import.meta.url),'utf8');
 assert.match(plist,/<key>CFBundleVersion<\/key>\s*<string>__BUNDLE_VERSION__<\/string>/);
 assert.match(plist,/<key>CFBundleShortVersionString<\/key>\s*<string>__SHORT_VERSION__<\/string>/);
 const pack=fs.readFileSync(new URL('../packaging/macos/build_app.sh',import.meta.url),'utf8');
 const settings=JSON.parse(fs.readFileSync(new URL('../packaging/macos/installer/settings.json',import.meta.url),'utf8'));
 assert.equal(settings.filesystem,'HFS+');
 assert.equal(settings.format,'UDZO');
 assert.equal(settings.background,'background.tiff');
 assert.equal(settings.contents[0].hide_extension,undefined,'FinderInfo changes after signing invalidate the app');
 assert.deepEqual(settings.contents.map(x=>[x.name,x.x,x.y]),[['Humanizer.app',220,272],['Applications',580,272]]);
 assert.match(pack,/Read Me First\.txt/);
 assert.match(pack,/Applications/);
});
