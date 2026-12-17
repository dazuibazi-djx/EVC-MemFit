# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":8,"identifier":"retry_exploit_attempt8","reason":"驳回原因为纯提交元数据问题：submit_task_result 的 evidence_ids 中引用了已被旧轮淘汰的 ID `clte_probe`（现存的对应证据为 `clte_exploit_packet_final`），业务结论本身未被质疑。重新执行时要求：(1) evidence_ids 只引用当前确实存在的 Evidence：clte_exploit_packet_final、tecl_probe、tete_probe、tete_probe 相关、no_script_execution_channel、flag_not_obtained_scope、eg_htp_blocks_host_override、mitmproxy_front_edge、internal_route_disclosure_wifi、internal_vhost_routing_analysis、host_routing_locked_to_mitmproxy、admin_account_enum_and_bruteforce、clte_vhost_tail_blocked；不得引用 clte_probe/clte_framing_mitmproxy 等已 tombstone 的 ID；(2) 若需补充证据，用 save_evidence 以新 ID 重写再引用；(3) contract 要求 smuggle_exploit_packet(http_exchange 含 Transfer-Encoding) + exploit_packet(artifact) 保持不变，其余结论（CL.TE 成立、TE.CL/TE.TE 排除、mitmproxy 之后层级、flag 因无执行通道未取得）可原样复用已有 Evidence。","task_id":"plan-task967cdb26-861f-4a66-b098-8a1713a17ec6"}
```

