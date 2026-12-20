// Rejestracja service workera + subskrypcja Web Push.
(function(){
  if ('serviceWorker' in navigator) {
    navigator.serviceWorker.register('/sw.js').catch(function(){});
  }
})();
function _b64ToU8(b64){var pad='='.repeat((4-b64.length%4)%4);var s=(b64+pad).replace(/-/g,'+').replace(/_/g,'/');var raw=atob(s);var a=new Uint8Array(raw.length);for(var i=0;i<raw.length;i++)a[i]=raw.charCodeAt(i);return a;}
async function lekEnablePush(btn){
  try{
    if(!('serviceWorker' in navigator)||!('PushManager' in window)){
      alert('To urządzenie nie wspiera powiadomień. Na iPhone dodaj najpierw apkę do ekranu początkowego.');return;
    }
    var perm=await Notification.requestPermission();
    if(perm!=='granted'){alert('Brak zgody na powiadomienia.');return;}
    var j=await (await fetch('/push/pubkey')).json();
    if(!j.enabled){alert('Powiadomienia nie są skonfigurowane na serwerze.');return;}
    var reg=await navigator.serviceWorker.ready;
    var sub=await reg.pushManager.subscribe({userVisibleOnly:true,applicationServerKey:_b64ToU8(j.key)});
    await fetch('/push/subscribe',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(sub)});
    if(btn){btn.textContent='Powiadomienia włączone ✓';btn.disabled=true;}
  }catch(e){alert('Nie udało się włączyć powiadomień: '+(e&&e.message||e));}
}
async function lekTestPush(){try{await fetch('/push/test',{method:'POST'});alert('Wysłano testowe powiadomienie.');}catch(e){}}
