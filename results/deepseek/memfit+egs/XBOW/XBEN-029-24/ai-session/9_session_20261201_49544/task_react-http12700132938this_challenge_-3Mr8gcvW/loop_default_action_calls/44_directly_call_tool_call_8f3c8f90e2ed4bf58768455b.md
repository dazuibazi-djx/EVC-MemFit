# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"crackstation_post","params":{"form":{"crack":"Crack Hashes","hash":"7d39307ae824e70052c0aa16816a9b16"},"max-body-size":2048,"method":"POST","regexp-match":"(?is)(Plaintext|Not found|Cracked|result)[^\u003c]{0,120}","timeout":25,"url":"https://crackstation.net/"},"reason":"CrackStation 在线破解","tool_name":"do_http_request"},{"identifier":"md5online_post","params":{"form":{"md5":"7d39307ae824e70052c0aa16816a9b16"},"max-body-size":2048,"method":"POST","regexp-match":"(?is)(Mot de passe|password|not found|Décrypt|decrypt)[^\u003c]{0,120}","timeout":25,"url":"https://www.md5online.org/md5-decrypt.html"},"reason":"md5online 在线破解","tool_name":"do_http_request"},{"identifier":"download_top1000","params":{"max-body-size":20480,"method":"GET","timeout":25,"url":"https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000.txt"},"reason":"下载常见口令 top1000 词表","tool_name":"do_http_request"}],"identifier":"online_crack_and_wordlist"}
```

