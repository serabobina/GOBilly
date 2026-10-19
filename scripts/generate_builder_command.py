import argparse
import sys
import os

def main():
    parser = argparse.ArgumentParser(description="Generate billy-builder commands from a file")
    parser.add_argument("filepath", help="Path to the txt file containing NAME and TOKEN")
    parser.add_argument("--proxy", required=True, help="Proxy URL to use in commands")
    parser.add_argument("--user-id", required=True, help="User ID to use in commands")
    
    args = parser.parse_args()

    if not os.path.exists(args.filepath):
        print(f"Error: File '{args.filepath}' not found.", file=sys.stderr)
        sys.exit(1)

    with open(args.filepath, 'r', encoding='utf-8') as file:
        for line_num, line in enumerate(file, 1):
            line = line.strip()
            if not line:
                continue

            parts = line.split()
            if len(parts) != 2:
                print(f"# [Skipped] Line {line_num} has invalid format. Expected 'NAME TOKEN', got: '{line}'", file=sys.stderr)
                continue

            name, token = parts
            command = f".\\main.exe branch add -channel 1 -name {name} -proxy {args.proxy} -token {token} -user-id {args.user_id}"
            print(command)

if __name__ == "__main__":
    main()