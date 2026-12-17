# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Call ID**: 3MqxFj0aIamYngtjnGdoPTWcbH4
- **Identifier**: find_browser_binary

## Parameters

### Parsed Parameters (YAML)

``````````yaml
accepted-exit-codes: "0"
accepted_exit_codes: ""
command: which google-chrome google-chrome-stable chromium chromium-browser chrome 2>/dev/null; ls /usr/bin | grep -i -E 'chrom|firefox' ; ls ~/.cache/ms-playwright 2>/dev/null; echo done
runtime_id: a52b39f1-1ffa-415b-9f2d-0212398652fe
shell: ""
timeout: 60
``````````

## Execution Result Preview

``````````
RESULT:
{
  "accepted_exit_codes": [
    0
  ],
  "duration_ms": 34,
  "exit_code": 0,
  "exit_code_accepted": true,
  "exit_code_available": true,
  "process_completed": true,
  "process_started": true,
  "shell": "bash",
  "termination_reason": "exit",
  "timed_out": false
}

OBSERVATIONS:
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 60 seconds timeout
[info] Stdout(stream):
/home/djx/.local/bin/chrome
chrome-gnome-shell
chromium-1255
chromium_headless_shell-1255
ffmpeg-1013
done

[info] Process observation complete in 34ms: exit_code=0, exit_code_available=true, accepted=true, timed_out=false


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/50_session_20261201_a52b3/task_react-http12700132847the_main_goal_i-3MqwiYEt/tool_calls/14_bash_find_browser_binary/manifest.json)
