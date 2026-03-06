# userinput.py
import sys

def main():
    try:
        user_input = input("prompt:")
        if user_input.strip().lower() == "stop":
            sys.exit(0)
    except EOFError:
        pass

if __name__ == "__main__":
    main()