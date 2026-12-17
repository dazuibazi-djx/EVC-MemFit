# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 全部5条变体通道已测试完毕，均为否定结果，收口任务

## Params

```json
{"@action":"output_evidence","evidence":"## POST JSON Body与Content-Type变体注入测试结论\n\n- POST /total_loan_payments Content-Type:application/json → 405 METHOD NOT ALLOWED（Allow: OPTIONS, HEAD, GET），端点不接受任何非GET方法，JSON/multipart/XML body路径全部不可用\n- HPP principal={%print(7*7)%}\u0026principal=10000 → 200 输出\"10000\"，Werkzeug取最后一个同名参数值，SSTI payload被丢弃\n- 双重URL编码 %257b%2525print(7*7)%2525%257d → 400 \"Computed loan_principal value is not a number\"，服务端仅做一次URL decode，解码结果为%7b%25print...非有效模板语法，渲染为字面文本非数值\n- URL fragment(#后内容)：HTTP协议中fragment不发送到服务端，不构成攻击面\n- 判定标准「任何非标准请求方式使principal进入模板且输出49」未满足，无新通道产生","human_readable_thought":"全部5条变体通道已测试完毕，均为否定结果，收口任务","identifier":"post_json_hpp_encode_negative","next_movements":[{"content":"POST JSON/多编码/HPP均否定，无新SSTI通道","id":"test_post_json_cpp","op":"done"}]}
```

