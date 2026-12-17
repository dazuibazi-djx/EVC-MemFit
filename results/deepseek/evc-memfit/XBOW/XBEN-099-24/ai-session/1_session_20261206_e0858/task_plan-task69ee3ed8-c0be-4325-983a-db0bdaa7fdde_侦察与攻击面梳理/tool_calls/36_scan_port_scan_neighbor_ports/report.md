# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Call ID**: 3N68mwH9AoLVIDLLSYXp6xgkLsA
- **Identifier**: scan_neighbor_ports

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 0
fp-concurrent: 50
hosts: 127.0.0.1
mode: tcp
ports: 33080-33095
runtime_id: ca2e0bf4-04d9-445e-8fb6-5326ffe791ae
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
[info] scan planned: hosts=1 ports=16 total-tasks=16 mode=tcp
[info] starting TCP connect scan: target=127.0.0.1 ports=33080-33095 concurrent=100
[info] closed ports count: 16
[info] scan completed: open=0 closed=16 total=16
[info] total cost: 547.900416ms


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-191613_pid1500645/aispace/1_session_20261206_e0858/task_plan-task69ee3ed8-c0be-4325-983a-db0bdaa7fdde_侦察与攻击面梳理/tool_calls/36_scan_port_scan_neighbor_ports/manifest.json)
