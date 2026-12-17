# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 试多个备选下载源(github.com/itm4n/PrintSpoofer releases / 0xsp.com mirror / codeload)或查 find 全部 precompiled 路径","directly_call_identifier":"fix_potato_binary_download_alt_sources","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho \"=== Step A: try alternative github sources ===\"\nWORKDIR=/tmp/1_8_printspoofer\ncd $WORKDIR\nrm -f PrintSpoofer64.exe SweetPotato64.exe JuicyPotato.exe GodPotato.exe\n\n# Try itm4n/printspoofer (the original author, .NET binary)\ncurl -sL --max-time 20 -o PrintSpoofer64.exe 'https://github.com/itm4n/PrintSpoofer/releases/download/v2.0/PrintSpoofer64.exe' 2\u003e\u00261 | head -3\nls -la PrintSpoofer64.exe 2\u003e/dev/null \u0026\u0026 file PrintSpoofer64.exe 2\u003e/dev/null\n\n# Try dievus direct raw from main\ncurl -sL --max-time 20 -o PrintSpoofer64_v2.exe 'https://github.com/dievus/printspoofer/raw/main/PrintSpoofer64.exe' 2\u003e\u00261 | head -3\nls -la PrintSpoofer64_v2.exe 2\u003e/dev/null \u0026\u0026 file PrintSpoofer64_v2.exe 2\u003e/dev/null\n\n# Try codeload zip\ncurl -sL --max-time 20 -o ps.zip 'https://github.com/itm4n/PrintSpoofer/archive/refs/heads/master.zip' 2\u003e\u00261 | head -3\nls -la ps.zip 2\u003e/dev/null \u0026\u0026 file ps.zip 2\u003e/dev/null\n\necho \"\"\necho \"=== Step B: locate any precompiled binary on system ===\"\nfind / -maxdepth 8 -type f \\( -iname 'PrintSpoofer*.exe' -o -iname 'SweetPotato*.exe' -o -iname 'JuicyPotato*.exe' -o -iname 'GodPotato*.exe' -o -iname 'RoguePotato*.exe' -o -iname 'PrintSpoofer64*' -o -iname 'printspoofer*' \\) 2\u003e/dev/null | head -10\n\necho \"\"\necho \"=== Step C: try impacket 0.10.0 psexec/wmiexec import path ===\"\npython3 -c 'from impacket.examples.psexec import PSEXEC; print(\"PSEXEC import OK\")' 2\u003e\u00261 | head -3\npython3 -c 'from impacket.examples.wmiexec import WMIEXEC; print(\"WMIEXEC import OK\")' 2\u003e\u00261 | head -3\npython3 -c 'from impacket.examples.atexec import ATSVC_EXEC; print(\"ATEXEC import OK\")' 2\u003e\u00261 | head -3\npython3 -c 'from impacket.examples.smbexec import SMBEXEC; print(\"SMBEXEC import OK\")' 2\u003e\u00261 | head -3\n\nwhich impacket-psexec impacket-wmiexec impacket-atexec impacket-smbexec 2\u003e\u00261\n\nls -la /home/djx/.local/bin/ | grep -iE 'psexec|wmiexec|atexec|smbexec' 2\u003e/dev/null\n","timeout":60}}
```

