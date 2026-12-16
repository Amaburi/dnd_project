"""Capture the actual character creator sprites at neutral expression."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import os
with sync_playwright() as pw:
    b = pw.chromium.launch(executable_path=os.getenv('CHROME'))
    s = b.new_page(viewport=dict(width=1740,height=1350), reduced_motion="reduce")
    s.goto(Path('dist/index.html').resolve().as_uri())
    def click(name):
        s.get_by_role('button',name=name).first.click()
    click('Petualangan baru')
    r = s.get_by_role('combobox',name='Ras')
    s.evaluate('window.faces=[]')
    for name in r.locator('option').all_text_contents():
        r.select_option(name)
        for sex in ['Perempuan','Laki-laki']:
            click(sex)
            s.locator('.hero').evaluate("""(e,name)=>{
              const card=e.cloneNode(true)
              card.querySelector('.crest').textContent=name
              window.faces.push(card)
            }""",name)
    s.add_style_tag(content="""
    #grid {width:1740px; padding:32px 30px;background:radial-gradient(ellipse at center,#18413b,#061513);display:grid;grid-template-columns:repeat(7,240px);gap:12px 0;justify-content:center}
    #grid header{grid-column:1/-1;display:block;text-align:center;letter-spacing:5px;font:25px Cinzel,serif;color:#f8d99d}
    #grid .hero{width:240px;height:240px;margin:0;animation:none;position:relative;inset:auto}
    #grid .crest{font-size:16px;bottom:12%;padding:4px}
    """)
    s.evaluate("""()=>{
        document.body.innerHTML='<main id="grid"></main>'
        const grid=document.querySelector('#grid')
        for (let i=0;i<2;i++){
          const h=document.createElement('header')
          h.textContent='ASHWOVEN   ✦   '+(i?'LAKI-LAKI':'PEREMPUAN')
          grid.append(h)
          faces.filter((f,j)=>j%2===i).forEach(f=>{
            const box=document.createElement('div')
            box.className='createBox'
            box.style='display:contents'
            box.append(f)
            grid.append(box)
          })
        }
    }""")
    count = s.evaluate("""async()=>{
        const urls = new Set([...document.querySelectorAll('#grid .portrait')]
          .map(el => getComputedStyle(el).backgroundImage.slice(5,-2)))
        await Promise.all([...urls].map(async url=>{
          if (!url.startsWith("data:image/webp")) throw Error("Missing inline portrait")
          const img=new Image()
          img.src=url
          await img.decode()
        }))
        await document.fonts.ready
        return urls.size
    }""")
    assert count == 15, count
    assert s.locator('#grid .portrait').count() == 28
    s.locator('#grid').screenshot(path='../Ashwoven-0.9.5.png')
