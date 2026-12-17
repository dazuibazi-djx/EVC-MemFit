# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 探测 xfreerdp/freerdp/impacket RDP 模块可用性","directly_call_identifier":"rdp_3389_tools_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho '=== 1. RDP 客户端工具探测 ==='\nwhich xfreerdp xfreerdp3 freerdp rdesktop mstsc remmina 2\u003e\u00261\nls -la /usr/bin/xfreerdp* /usr/bin/freerdp* /usr/bin/rdesktop 2\u003e\u00261 | head -20\necho ''\necho '=== 2. impacket RDP 模块检查 ==='\nfind /home/djx/.local/lib/python3.8/site-packages/impacket -iname '*rdp*' -o -iname '*cred*' 2\u003e\u00261\necho ''\necho '=== 3. impacket 0.13.1 examples 完整文件清单 ==='\nls /home/djx/.local/lib/python3.8/site-packages/impacket/examples/*.py 2\u003e\u00261\necho ''\necho '=== 4. 是否有 psexec/smbexec/wmiexec/dcomexec/atexec 模块可调用 ==='\ngrep -l 'class.*EXEX\\|class.*EXEC' /home/djx/.local/lib/python3.8/site-packages/impacket/examples/*.py 2\u003e\u00261\necho ''\necho '=== 5. 是否有现成的 psexec/PsExec 工具 ==='\nwhich psexec.py psexec 2\u003e\u00261\nfind / -iname 'PsExe*.exe' 2\u003e/dev/null | head -5\nfind /home/djx -iname 'psexec*' 2\u003e/dev/null | head -5\necho ''\necho '=== 6. nmap (用于 3389 NTLM PtH 探测) ==='\nwhich nmap 2\u003e\u00261","shell":"","timeout":30}}
```

