# AutoBackup Sentinel

Monitors a specified directory for file changes and automatically creates compressed backups. This tool ensures your important files are consistently backed up without manual intervention.

## Features

*   Monitors a directory for file modifications.
*   Automatically creates compressed (zip) backups of changed files.
*   Configurable backup frequency.

## Setup

1.  Initialize the Go module:
    ```bash
    go mod init autobackup-sentinel
    ```

## Usage

Run the application from your terminal:

```bash
go run main.go
```

## License

This project is licensed under the MIT License.
