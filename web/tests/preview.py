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
   for m in range(8):
    s.get_by_label('Pratinjau ekspresi').select_option(str(m))
    combos.add(s.locator('.hero > div').evaluate('e=>e.className+e.style.backgroundPosition'))
 assert len(combos)==224,len(combos)
 print('224 faces')
 s.evaluate("v=>localStorage.setItem('ashwoven.5.auto',v)",Path('tests/v5.json').read_text())
 s.reload()
 click('Lanjutkan · Nara')
 click('Jelajah')
 for a in ['Ambil','Istana','Berangkat','Ambil','Kedai','Berangkat','Ambil','Hutan','Berangkat','Ambil']:
  s.locator('dialog').get_by_role('button',name=a).first.click()
 s.screenshot(path='/tmp/six.jpg')
 click('Tutup')
 click('Tas')
 click('Jubah bintang')
 s.reload()
 click('Lanjutkan · Nara')
 click('Tas')
 assert 'Jubah bintang' in s.locator('dialog h3').inner_text()
 assert 'Kalung bulan' in s.locator('dialog').inner_text()
 print('inventory ok')
