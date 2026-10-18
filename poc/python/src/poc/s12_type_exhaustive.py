from typing import Literal

Light = Literal["red", "green"]


def next_light(light: Light) -> Light:
    if light == "red":
        return "green"
    return "red"
