import os
from playwright.sync_api import sync_playwright
from pathlib import Path
with sync_playwright() as p:
 b=p.chromium.launch(executable_path=os.getenv("CHROME"),args=['--no-sandbox'])
 for w,h in [(1366,768),(390,844),(320,640)]:
  s=b.new_page(viewport={'width':w,'height':h},reduced_motion='reduce')
  s.set_default_timeout(3000)
  s.on('pageerror',lambda e:print(str(e)[:150]))
  s.goto(Path('dist/index.html').resolve().as_uri())
  def click(x): s.get_by_role('button',name=x,exact=True).click()
  def snap(k):
   assert s.evaluate('document.documentElement.scrollWidth<=innerWidth')
   assert s.locator('.world').evaluate("el => getComputedStyle(el).backgroundImage.includes('data:image/webp')")
   print(w,k,s.evaluate('document.body.scrollHeight'))
   if w>320:s.screenshot(path=str(Path.cwd()/'dist'/(str(w)+k+'.jpg')),full_page=True)
  snap('menu')
  click('Petualangan baru');s.get_by_label('Kelas').select_option('Bard');click('Mulai perjalanan');click('Lewati prolog');snap('play')
  click('Amati pantai');assert s.locator('.portrait').count()==0
  s.fill('.composer input','berikan itu');click('Kirim');assert 'Pilih' in s.inner_text('[role=status]')
  s.fill('.composer input','tanya Lyra');click('Kirim')
  click('Simpan & muat');click('Simpan manual')
  s.evaluate('Math.random=()=>0.98')
  click('Buka pintu');snap('roll');click('Nyanyikan lagu');click('Ke kemah');click('Bicara dengan Kael');click('Istirahat');s.reload();s.get_by_text('Lanjutkan · Nara').click()
  click('Kronik');assert s.locator('dialog article').count()==8
  click('Tutup');click('Simpan & muat');click('Muat dan ganti autosave');click('ID')
  s.evaluate('Math.random=()=>0')
  click('Open door')
  for i in range(4):click('Sing')
  click('Rest');assert 'Three bells' in s.inner_text('.story')
  s.close()
