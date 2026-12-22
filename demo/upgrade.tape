Output demo/upgrade.gif
Source demo/common.tape
Hide
Type "clear; docker run --rm -it gpk-demo bash"
Enter
Sleep 2s
Type "gpk list >/dev/null 2>&1; gpk outdated >/dev/null 2>&1; gpk hold typescript; clear"
Enter
Sleep 13s
Show
Type "gpk outdated"
Enter
Sleep 2.5s
Type "gpk upgrade ruff prettier"
Enter
Sleep 2s
Type "y"
Enter
Sleep 9s
