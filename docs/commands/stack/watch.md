# watch

`cfnrain watch <stack>` shows the status of a stack while it changes. Use it for a deploy that another tool started, or after `deploy --detach`.

```sh
cfnrain deploy app.yaml app-prod -y --detach
cfnrain watch app-prod
```

If the stack is not changing, `watch` stops with an error. Add `-w` (`--wait`) to wait until a change starts. With `--wait`, if the stack does not exist yet, `watch` prints a warning, which helps catch a wrong stack name, and then waits for the stack to appear before it watches the deployment. Without `--wait`, a missing stack is reported as an error. Press Ctrl+C to stop waiting.
