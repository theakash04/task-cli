# Task CLI

A small terminal task tracker I made while learning Go.

Nothing fancy here. Just a simple beginner project that lets you add tasks, update them, mark them as in progress or done, and list them from the command line. Data is stored in a local `todos.json` file.

## Commands

```bash
task-cli add "Buy groceries"
task-cli update 1 "Buy groceries and milk"
task-cli del 1
task-cli mark-in-progress 1
task-cli mark-done 1
task-cli list todo
task-cli list in-progress
task-cli list done
task-cli list all
```

Also supported:

```bash
task-cli working 1
task-cli done 1
task-cli list pending
```

## Build

```bash
go build -o task-cli
```

Run it locally with:

```bash
./task-cli list all
```

## Install Globally

If you want to use it from anywhere:

```bash
go install
```

Go usually installs binaries into:

```bash
$HOME/go/bin
```

If that is not already in your `PATH`, add it.

For bash:

```bash
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

For zsh:

```zsh
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

Then you can run:

```bash
task-cli list all
```

## Linux Terminal Integration

If you want pending tasks to show when a new terminal opens, add this to `~/.bashrc` or `~/.zshrc`:

```bash
# Show pending todos when a new terminal opens
show_todos() {
    if command -v task-cli >/dev/null 2>&1; then
        echo "Pending Tasks"
        echo "-------------"
        task-cli list todo
        task-cli list in-progress
        echo
    fi
}

show_todos
```

Linux only.
