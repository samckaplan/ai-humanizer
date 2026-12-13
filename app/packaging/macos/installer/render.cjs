// Optional asset regeneration with an existing Electron binary; no downloads.
const {app,BrowserWindow}=require('electron');
const fs=require('node:fs');const path=require('node:path');const {execFileSync}=require('node:child_process');
app.setPath('userData',process.env.HUMANIZER_ART_PROFILE || '/private/tmp/humanizer-installer-art');
app.setActivationPolicy('prohibited');app.commandLine.appendSwitch('force-device-scale-factor','1');
app.whenReady().then(async()=>{
 const win=new BrowserWindow({show:false,width:800,height:520,webPreferences:{offscreen:true,backgroundThrottling:false}});
 await win.loadFile(path.join(__dirname,'background.html'));await win.webContents.executeJavaScript('document.fonts.ready');
 for(const scale of [1,2]){
  win.setContentSize(800*scale,520*scale);win.webContents.setZoomFactor(scale);await new Promise(r=>setTimeout(r,200));
  const file=path.join(__dirname,scale===1?'background.png':'background@2x.png');
  fs.writeFileSync(file,(await win.webContents.capturePage()).toPNG());
  execFileSync('/usr/bin/sips',['-z',String(520*scale),String(800*scale),'-s','dpiWidth',String(72*scale),'-s','dpiHeight',String(72*scale),file],{stdio:'ignore'});
 }
 win.destroy();app.quit();
}).catch(e=>{console.error(e);app.exit(1)});
