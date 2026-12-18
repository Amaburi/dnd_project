"""Exercise the offline directory and all eight positions per resident."""
import json
import os
from pathlib import Path
from playwright.sync_api import sync_playwright

build = Path("dist/index.html")
cast = Path("../internal/cast")
html = build.read_text()
assert not any(s in html for s in json.loads((cast / "secrets.json").read_text()).values())
names = [p["name"] for p in json.loads((cast / "public.json").read_text())]
with sync_playwright() as driver:
    browser = driver.chromium.launch(executable_path=os.getenv("CHROME"))
    page = browser.new_page(viewport={"width": 320, "height": 640})
    page.set_default_timeout(4000)
    page.goto(build.resolve().as_uri())
    page.get_by_role("button", name="Kelola campaign").first.click()
    page.locator(".residents summary").click()
    page.evaluate("""async names => {
        const get = s => document.querySelector('.residents '+s)
        const update = async (el, value) => {
            Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el),'value').set.call(el,value)
            el.dispatchEvent(new Event(el.tagName==='INPUT'?'input':'change',{bubbles:true}))
            await new Promise(r=>setTimeout(r,0))
        }
        for (const name of names) {
            await update(get('input'),name)
            const button = [...document.querySelectorAll('.residentsGrid button')].find(b=>b.querySelector('strong').textContent===name)
            if(!button) throw Error(name+" "+get(".residentsGrid").innerText)
            button.click()
            await new Promise(r=>setTimeout(r,0))
            const chat=get(".profile .exchange")
            if(!chat||!chat.innerText.includes(name)) throw Error("Missing dialogue "+name)
            chat.querySelector("button").click()
            await new Promise(r=>setTimeout(r,0))
            if(chat.querySelectorAll(".voice").length!==2)throw Error("Missing reply "+name)
            const positions = new Set()
            for (let i=0;i<8;i++){
                await update(get('select'),String(i))
                const style = getComputedStyle(get('.cameo .portrait'))
                if(style.backgroundImage==='none') throw Error(name)
                positions.add(style.backgroundPosition)
            }
            if(positions.size!==8) throw Error(name)
            get('.profile button').click()
            await new Promise(r=>setTimeout(r,0))
        }
    }""", names)
    browser.close()
print("PASS directory, 800 expression selections and spoiler check")
