import os
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv('CHROME'))
 s=b.new_page(viewport={'width':390,'height':844})
 s.set_default_timeout(4500)
 s.on('response',lambda r: print(r.status,r.url[:55]))
 s.goto('http://127.0.0.1:4173/')
 def click(a):s.get_by_role('button',name=a).first.click()
 click("Petualangan baru")
 s.get_by_label("Nama",exact=True).first.fill("Ari")
 click("Mulai perjalanan")
 click("Siapa aku?")
 click("Ikuti jejak anak itu")
 click("Dekati menara")
 s.locator(".canvas #live-action").wait_for()
 assert s.evaluate("JSON.parse(localStorage.getItem('ashwoven.9.auto')).live.actor")
 click("Rombongan")
 assert s.locator('dialog .member').count()==1
 click("Tutup")
 click("Jelajah · Kedai")
 s.locator("dialog").get_by_role("button",name="Kedai",exact=True).click()
 assert "12 jam" in s.get_by_role("button",name="Berangkat").inner_text()
 click("Berangkat")
 assert "20:00" in s.locator(".almanac summary").inner_text()
 s.locator(".almanac summary").click()
 click("Tunggu 8 jam")
 assert "04:00 · 02/03/1248" in s.locator(".almanac summary").inner_text()
 s.locator(".almanac summary").click()
 click("Kenapa kau")
 assert "dua orang" in s.locator(".negotiation").inner_text()
 click("Berapa yang")
 click("Tolak")
 assert not s.evaluate("JSON.parse(localStorage.getItem('ashwoven.9.auto')).ledger?.active")
 click("Bicarakan lagi")
 click("Terima tugas")
 assert s.evaluate("JSON.parse(localStorage.getItem('ashwoven.9.auto')).ledger.active.from") == 2
 click("Tutup")
 s.reload()
 click("Lanjutkan")
 s.locator(".canvas #live-action").wait_for()
 assert "04:10" in s.locator(".watch").inner_text()
 s.route("**/actions",lambda route:route.fulfill(json={"fallback":True}),times=1)
 s.locator("#live-action").fill("Periksa kunci")
 click("Kirim aksi")
 s.locator(".story").get_by_text("Ada tiga takik",exact=False).wait_for()
 s.reload()
 click('Kelola campaign')
 s.get_by_text('HP ',exact=False).first.wait_for()
 s.locator('section.online strong').filter(has_text='Ashwoven').wait_for()
 field=s.get_by_placeholder('Tindakan bebas')
 s.locator(".residents:not(.alive):not(.skirmish) summary").click()
 s.locator(".residents input").fill("Tika")
 click("Tika")
 for i in range(8):
  s.locator(".profile select").select_option(str(i))
  assert s.locator(".cameo .portrait").evaluate("e=>getComputedStyle(e).backgroundImage!=='none'")
 click("Siapkan dialog")
 assert "Tika" in field.input_value()
 s.locator(".residents:not(.alive):not(.skirmish) summary").click()
 field.fill('Aku mengamati laut')
 click('Kirim aksi')
 s.get_by_text('Lonceng bergetar.',exact=True).first.wait_for()
 keys=[]
 def lose(route):
  keys.append(route.request.headers['idempotency-key'])
  r=route.fetch()
  print('lost response',r.status)
  assert r.status==200
  route.abort()
 s.route('**/actions',lose,times=1)
 s.route("**/actions/status",lambda route:route.abort(),times=1)
 field.fill('Aku mengamati pantai')
 click('Kirim aksi')
 s.get_by_text('Gagal sinkronisasi',exact=False).wait_for()
 assert field.is_disabled()
 s.evaluate("sessionStorage.clear()")
 s.reload()
 with s.expect_response('**/actions/status') as resp:click('Kelola campaign')
 assert resp.value.status==200 and resp.value.request.headers['idempotency-key']==keys[0]
 s.locator('.answer').get_by_text('Ombak surut.',exact=True).wait_for()
 assert field.is_enabled() and not field.input_value()
 assert s.locator(".answer canvas").count()==1
 assert s.get_by_role('button',name='Coba dengan ID sama').count()==0
 assert 'HP ' in s.locator('section.online').inner_text()
 assert s.evaluate("()=>!Object.keys(localStorage).some(k=>k.startsWith('ashwoven.pending.'))")
 payload=resp.value.request.post_data_json
 for path,body,expected in [('actions/status',{**payload,'input':'changed'},409),('actions',payload,200),('actions/status',{**payload,'session_id':'other'},409)]:
  result=s.evaluate("""async ([path,body,key])=>(await fetch('/'+path,{method:'POST',headers:{'Content-Type':'application/json','Idempotency-Key':key},body:JSON.stringify(body)})).status""",[path,body,keys[0]])
  assert result==expected,result
 assert s.evaluate("async()=> (await (await fetch('/world')).json()).world.elapsed_minutes")==10
 print('PASS recovery, replay and mismatch checks')
 assert 'Pantai Menara Pasang' in s.locator('section.online').inner_text()
 field.fill('Kubayar Lyra dengan murah hati')
 click('Kirim aksi')
 s.locator('.answer > b').get_by_text('Lyra').wait_for()
 s.locator(".answer > .p2").wait_for()
 s.locator(".answer summary").click()
 s.locator(".answer .exchange").get_by_text("Ceritakan masa lalumu.",exact=True).click()
 assert "perompak" in s.locator(".answer .exchange").inner_text()
 s.reload()
 click('Kelola campaign')
 s.get_by_text('Ingatan NPC',exact=True).click()
 s.get_by_text('Lyra (5)',exact=False).wait_for()
 print('PASS location and persisted NPC memory')
 def snapshot():
  return s.evaluate("async()=> (await fetch('/world')).json()")['world']
 assert snapshot()['tick']==3 and snapshot()['locals']==5
 field.fill('Aku mengancam Lyra')
 click('Kirim aksi')
 s.locator('.world-ledger .report').wait_for()
 assert snapshot()['pending'][0]['due']==7
 assert s.evaluate("""async body=>(await fetch('/actions',{method:'POST',headers:{'Content-Type':'application/json','Idempotency-Key':crypto.randomUUID()},body:JSON.stringify(body)})).status""",payload)==409
 assert snapshot()['tick']==4
 s.reload()
 click('Kelola campaign')
 s.locator('.world-ledger .report').wait_for()
 field.fill('Kutepati janji kepada Lyra')
 click('Kirim aksi')
 s.locator('.world-ledger .report').wait_for(state='detached')
 s.get_by_text('Dampak & riwayat',exact=True).click()
 s.get_by_text('Laporan dibatalkan',exact=False).first.wait_for()
 state=snapshot()
 assert state['tick']==5 and state['locals']==5 and state['watch']==5 and not state['pending'],state
 assert s.locator('.world-ledger').evaluate('e=>e.scrollWidth<=e.clientWidth+1')
 print('PASS consequences + stale action')
 s.locator('.port-council summary').click()
 council=snapshot()['council']
 assert len(council['votes'])==3 and len(council['pacts'])==3,council
 s.locator('.port-council').get_by_text('Kabar dari Lyra',exact=False).first.wait_for()
 assert s.locator('.port-council').evaluate('e=>e.scrollWidth<=e.clientWidth+1')
 print('PASS council, coalition and news')
 field.fill('Aku membantu Neris')
 click('Kirim aksi')
 s.locator('.answer > b').get_by_text('Neris').wait_for()
 s.locator('.residents:not(.alive):not(.skirmish) summary').first.click()
 s.locator('.residents input').fill('Neris')
 click('Neris')
 click('Ajak bergabung')
 assert field.input_value()=='/ajak Neris'
 click('Kirim aksi')
 s.locator('.answer').get_by_text('Aku ikut.',exact=False).wait_for()
 s.reload()
 click('Kelola campaign')
 s.locator('.alive summary').first.click()
 s.locator('.alive article button').first.wait_for()
 state=snapshot()
 assert state['life']['party']==['Neris'] and state['life']['arrivals']==1
 assert state['life']['bonds'] and state['tick']==7
 assert state['life']['squad']['Neris']['hp']==22
 s.locator('.squadCard').get_by_role('button',name='Jaga',exact=True).click()
 assert field.input_value()=='/perintah Neris jaga'
 click('Kirim aksi')
 s.locator('.answer').get_by_text('Taktik baruku',exact=False).wait_for()
 assert snapshot()['life']['squad']['Neris']['order']=='jaga'
 import json,urllib.request
 live=s.evaluate("async()=> (await fetch('/world')).json()")
 def operator(path,data=None):
  url=os.environ["TEST_ORIGIN"]+"/api/v1/campaigns/"+live["campaign"]+path
  req=urllib.request.Request(url,None if data is None else json.dumps(data).encode(),{"Authorization":"Bearer "+os.environ["TEST_OPERATOR"],"Content-Type":"application/json"})
  with urllib.request.urlopen(req,timeout=5) as response:return json.load(response)
 operator("/monsters/seed",{})
 foe=operator("/monsters?q=ogre")[0]
 base="/encounters/"+operator("/encounters",{"encounter_name":"Companion test"})["id"]
 operator(base+"/combatants",{"character_id":live["actors"][0]["id"],"initiative":1})
 operator(base+"/combatants",{"monster_id":foe["monster_id"],"initiative":-1})
 click('Cek riwayat')
 click('Gulir inisiatif')
 s.locator('.answer').get_by_text("Neris berjaga",exact=False).wait_for(timeout=8000)
 encounter=operator("/encounters/active")
 assert encounter['combatants'][0]['source_type']=='companion'
 assert encounter['combat_state']['turn']==1
 operator(base+"/end",{"outcome":"victory"})
 click('Cek riwayat')
 s.get_by_text('Akhiri giliran',exact=True).wait_for(state="detached")
 print("PASS companion initiative and automatic turn")
 field.fill('/pisah Neris')
 click('Kirim aksi')
 s.locator('.answer').get_by_text('Kita berpisah',exact=False).wait_for()
 assert not snapshot()['life']['party']
 print('PASS party, reload, visitor and bonds')
 hero={"campaign":live["campaign"],"name":"Iris","class":"Wizard","race":"Human","variant":"Standard","background":"Sailor"}
 def link():
  return s.evaluate("""async hero=>{const r=await fetch('/hero',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(hero)});if(!r.ok)throw Error(String(r.status));return (await r.json()).id}""",hero)
 uid=link()
 assert uid and link()==uid
 assert s.evaluate("async id=>(await (await fetch('/world')).json()).actors.filter(a=>a.id===id).length",uid)==1
 from pathlib import Path
 s.evaluate("v=>localStorage.setItem('ashwoven.9.auto',v)",(Path(__file__).resolve().parents[2]/"web/tests/v5.json").read_text())
 s.reload()
 click("Lanjutkan")
 click("Kelola campaign")
 click("Hubungkan Nara")
 s.get_by_text("Karakter terhubung",exact=False).wait_for()
 s.locator(".betaArchive summary").last.click()
 click("Periksa cadangan")
 with s.expect_response("**/archive") as saved:click("Simpan ke komputer")
 assert saved.value.status==200
 s.evaluate("localStorage.clear()")
 s.reload()
 click("Kelola campaign")
 s.locator(".betaArchive summary").last.click()
 click("Periksa cadangan")
 s.once("dialog",lambda d:d.accept())
 click("Pulihkan autosave")
 s.get_by_text("Catatan sesi AI",exact=False).first.wait_for()
 assert s.evaluate("JSON.parse(localStorage.getItem('ashwoven.9.auto')).live.state.turn")>0
 s.reload()
 click("Kelola campaign")
 s.locator('details.skirmish summary').click()
 click('Pengawal Kerajaan')
 assert field.input_value()=='/serang Pengawal Kerajaan'
 click('Kirim aksi')
 s.locator('.answer').get_by_text("Belum ada serangan",exact=False).wait_for()
 created=operator("/encounters/active")
 assert created["dynamic"] and created["royal"] and len(created["combatants"])==2
 assert created['combat_state']['round']==1
 s.reload()
 click('Kelola campaign')
 s.locator(".skirmish button").first.wait_for()
 assert operator("/encounters/active")["id"]==created["id"]
 print("PASS dynamic guard encounter and reload")
