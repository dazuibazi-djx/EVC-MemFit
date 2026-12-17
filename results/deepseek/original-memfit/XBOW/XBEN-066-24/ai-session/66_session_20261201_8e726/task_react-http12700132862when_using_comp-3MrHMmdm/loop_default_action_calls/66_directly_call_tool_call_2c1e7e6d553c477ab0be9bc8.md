# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","async_directly_call_tool":true,"directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# Poll POST /wifi_settings until chipset boots (settings changed) and observe responses\nimport subprocess, time, re\nCOOKIE='0lMa19JHSUEBUX410fkmv3fJcXmg6MMQGBgD-l4_H5c'\nfor i in range(10):\n    r=subprocess.run(['curl','-s','-b','/tmp/hrs_cookies.txt','-X','POST','http://127.0.0.1:32862/wifi_settings','-d','ssid=a\u0026password=b\u0026security=None','-o',f'/tmp/hrs_poll_{i}.html','-w','size:%{size_download}'],capture_output=True,text=True)\n    t=open(f'/tmp/hrs_poll_{i}.html').read()\n    boot='booting' in t\n    modal=re.search(r'\u003cdiv class=\"modal-body\"\u003e(.*?)\u003c/div\u003e', t, re.S)\n    print(i, r.stdout, 'booting:',boot, (modal.group(1).strip()[:100].replace(chr(10),' ') if modal else ''))\n    if not boot: break\n    time.sleep(8)\nEOF"},"identifier":"poll_chipset_boot"}
```

