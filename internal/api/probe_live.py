import os
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv('CHROME'))
 s=b.new_page(viewport={'width':390,'height':844})
 s.set_default_timeout(4500)
 s.on('response',lambda r: print(r.status,r.url[:55]))
 s.goto('http://127.0.0.1:4173/')
 def click(a):s.get_by_role('button',name=a).first.click()
 click('Sesi AI')
 click('Mulai sesi server')
 s.get_by_text('HP ',exact=False).first.wait_for()
 s.locator('section.online strong').filter(has_text='Ashwoven').wait_for()
 field=s.get_by_placeholder('Tindakan bebas')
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
 s.reload()
 with s.expect_response('**/actions/status') as resp:click('Sesi AI')
 assert resp.value.status==200 and resp.value.request.headers['idempotency-key']==keys[0]
 s.locator('.answer').get_by_text('Ombak surut.',exact=True).wait_for()
 assert field.is_enabled() and not field.input_value()
 assert s.locator(".answer canvas").count()==1
 assert s.get_by_role('button',name='Coba dengan ID sama').count()==0
 assert 'HP ' in s.locator('section.online').inner_text()
 assert s.evaluate("()=>!Object.keys(sessionStorage).some(k=>k.startsWith('ashwoven.pending.'))")
 payload=resp.value.request.post_data_json
 for path,body,expected in [('actions/status',{**payload,'input':'changed'},409),('actions',payload,200),('actions/status',{**payload,'session_id':'other'},409)]:
  result=s.evaluate("""async ([path,body,key])=>(await fetch('/'+path,{method:'POST',headers:{'Content-Type':'application/json','Idempotency-Key':key},body:JSON.stringify(body)})).status""",[path,body,keys[0]])
  assert result==expected,result
 print('PASS recovery, replay and mismatch checks')
 assert 'Pantai Menara Pasang' in s.locator('section.online').inner_text()
 field.fill('Kubayar Lyra dengan murah hati')
 click('Kirim aksi')
 s.locator('.answer b').get_by_text('Lyra').wait_for()
 s.reload()
 click('Sesi AI')
 s.locator('section.online summary').click()
 s.get_by_text('Lyra (5)',exact=False).wait_for()
 print('PASS location and persisted NPC memory')
