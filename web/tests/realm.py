from playwright.sync_api import sync_playwright
from pathlib import Path
import os
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROME'))
 s=b.new_page(viewport={'width':390,'height':844})
 s.set_default_timeout(2500)
 s.on('pageerror',lambda e:print(str(e)[:100]))
 s.goto(Path('dist/index.html').resolve().as_uri())
 def click(a):s.get_by_role('button',name=a).first.click()
 click('Petualangan baru')
 assert s.locator('.hero .p0').count()
 r=s.get_by_role('combobox',name='Ras')
 combos=set()
 for name in r.locator('option').all_text_contents():
  r.select_option(name)
  for sex in ['Laki-laki','Perempuan']:
   click(sex)
   combos.add(s.locator('.hero > div').evaluate('e=>e.className+e.style.backgroundPosition'))
 assert len(combos)==28,len(combos)
 s.wait_for_timeout(500)
 s.screenshot(path='/tmp/creator.jpg',full_page=True)
 s.evaluate("v=>localStorage.setItem('ashwoven.4.auto',v)",Path('tests/legacy.json').read_text())
 s.reload()
 for a in ['Lanjutkan · Nara','Takhta','Berlayar ke Velis','Isi lumbung','Berlayar ke Namar','Iblis Varos','Berlayar ke Aruna','Ambil mahkota']:
  click(a)
  if a.endswith('Namar'):s.screenshot(path='/tmp/vow.jpg')
 assert 'Penguasa Aruna' in s.locator('dialog').inner_text()
 s.set_viewport_size({'width':1366,'height':768})
 s.reload()
 click('Lanjutkan · Nara')
 click('Takhta')
 assert 'Penguasa Aruna' in s.locator('dialog').inner_text()
 print('ok')
