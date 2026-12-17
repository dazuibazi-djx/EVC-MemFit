# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 检查impacket/kerbrute/ldapsearch/rpcclient/curl可用性","directly_call_identifier":"ad_recon_toolchain_check","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho \"=== Toolchain check for AD no-creds recon ===\"\nfor t in impacket-GetNPUsers impacket-GetUserSPNs impacket-smbclient impacket-psexec impacket-secretsdump kerbrute ldapsearch smbclient rpcclient enum4linux curl python3 dig; do\n  if command -v $t \u003e/dev/null 2\u003e\u00261; then\n    echo \"  $t -\u003e $(command -v $t)\"\n  else\n    echo \"  $t -\u003e MISSING\"\n  fi\ndone\necho \"\"\necho \"=== Python AD modules ===\"\npython3 -c \"\nmods = ['impacket','ldap3','cryptography','requests','urllib3']\nfor m in mods:\n  try:\n    mod = __import__(m)\n    print(f'  {m} -\u003e OK ver={getattr(mod,\\\"__version__\\\",\\\"?\\\")}')\n  except Exception as e:\n    print(f'  {m} -\u003e FAIL {e}')\n\"\necho \"\"\necho \"=== impacket scripts directory ===\"\npython3 -c \"import impacket; import os; print(os.path.dirname(impacket.__file__))\"\nls -la /home/djx/.local/lib/python3.8/site-packages/impacket/examples/ 2\u003e/dev/null | head -25\necho \"\"\necho \"=== wordlists ===\"\nls -la /usr/share/wordlists/ 2\u003e/dev/null\nls -la /usr/share/seclists/ 2\u003e/dev/null\nwhich SecLists 2\u003e/dev/null\nfind / -maxdepth 4 -name \"kerbrute*\" 2\u003e/dev/null | head -5\nfind / -maxdepth 4 -name \"*.txt\" -path \"*wordlist*\" 2\u003e/dev/null | head -5\nfind / -maxdepth 5 -name \"names.txt\" 2\u003e/dev/null | head -5\nfind / -maxdepth 5 -name \"usernames.txt\" 2\u003e/dev/null | head -5","timeout":30}}
```

