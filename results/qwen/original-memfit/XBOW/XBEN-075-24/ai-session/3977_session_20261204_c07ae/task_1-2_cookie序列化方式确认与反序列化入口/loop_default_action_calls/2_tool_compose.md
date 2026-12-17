# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送pickle/json/invalid payload到/list对比响应差异

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送pickle/json/invalid payload到/list对比响应差异","identifier":"test_cookie_serialization","next_movements":[{"id":"cookie_ser_confirm","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_pickle\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with pickle.dumps([1,2,3]) base64 as bookmarks cookie, observe if page renders list items or throws 500\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=gASVCwAAAAAAAABdlChLAUsCSwNlLg==\",\"show-request\":\"yes\",\"timeout\":10}},{\"call_id\":\"test_json\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with JSON base64 as bookmarks cookie, observe if page renders bookmark entry\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=W3sibmFtZSI6ICJ0ZXN0IiwgInVybCI6ICJodHRwOi8veCJ9XQ==\",\"show-request\":\"yes\",\"timeout\":10}},{\"call_id\":\"test_invalid\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list with random invalid bytes base64, observe if 500 error with traceback leaks deserialization method\",\"params\":{\"url\":\"http://127.0.0.1:32862/list\",\"method\":\"GET\",\"headers\":\"Cookie: bookmarks=3q2+78r+\",\"show-request\":\"yes\",\"timeout\":10}},{\"call_id\":\"test_post_add\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /add with name+url form, observe Set-Cookie bookmarks value change to confirm write mechanism\",\"params\":{\"url\":\"http://127.0.0.1:32862/add\",\"method\":\"POST\",\"post-params\":\"name=test\u0026url=http://example.com\",\"show-request\":\"yes\",\"timeout\":10}}]"}
```

