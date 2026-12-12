# Offline Arch Wiki

Offline arch wiki is a tool to search a local arch wiki.

## Description

Offline arch wiki uses a dmenu to provide the user with the html files.
xdg-open is used to open a browser that then serves you the file as a page.

## Getting Started

### Dependencies

* golang
* make
* locally installed arch wiki
* A dmenu program with stdin mode

### Installing

* You will need to clone the repository.
* Go into the cloned repository and use the command ``make`` or ``make install``.
* If you're missing the local arch wiki, you can install it on arch with ``sudo pacman -Sy arch-wiki-docs``.
* You can use these commands for example.
```sh
~ git clone https://github.com/KirppuAapo/offline-arch-wiki.git
~ cd offline-arch-wiki
~ make install
```

### Executing program

* If you used ``make install``, the program the program is in your $PATH and can be simply called with ``offline-arch-wiki``.
* Otherwise you can use ``./offline-arch-wiki`` which will refer to the binary built in the repository.


## Help

`make` fails during configuration if the ``CMD`` executable is not in your ``PATH`` or if ``AWP`` is not an existing directory.

* **Launcher (``CMD``):** Defaults to ``"wofi -i -d"``. Either install `wofi` or pass another launcher command, such as ``CMD="rofi -dmenu"`` (on X11) or ``CMD="dmenu -i"``.
* **Arch Wiki path (``AWP``):** Must point to an existing directory containing your Arch Wiki files.

Example:

```sh
make install CMD="dmenu -i" AWP="/path/to/arch-wiki/html/en"
```
If your program compiled and it doesn't work, you can use the -l flag to enable logging.
```sh
~ offline-arch-wiki -l
```

## Authors

Contributors names and contact info

ex. Dominique Pizzie  
ex. [@DomPizzie](https://twitter.com/dompizzie)

## License

This project is licensed under the [NAME HERE] License - see the LICENSE.md file for details