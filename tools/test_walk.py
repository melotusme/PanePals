"""Run the Wayland walk timer without requiring a compositor on the build Mac."""
import runpy
import tempfile
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock, patch

gi = Mock()
gi.repository.Gtk.Application = object
with patch.dict("sys.modules", {"gi": gi, "gi.repository": gi.repository}), patch("ctypes.CDLL"):
    desktop = runpy.run_path(str(Path(__file__).resolve().parents[1] / "panepals.py"))

Pet = desktop["Pet"]
screen = SimpleNamespace(width=1200, height=800)
spot = desktop["free_spot"]
assert spot([18, 18], [[18, 18]], screen) == [174, 18]
assert spot([18, 18], [[18, 18], [174, 18]], screen) == [18, 187]
assert spot([18, 18], [[174, 18]], screen) == [18, 18]

app = SimpleNamespace(pets=[], meeting=None)
for key in ("one", "two"):
    pet = object.__new__(Pet)
    pet.key, pet.app = key, app
    pet.window, pet.picture = Mock(), Mock()
    pet.window.get_visible.return_value = True
    pet.window.get_display().get_monitors().get_item().get_geometry.return_value = screen
    pet.dragging, pet.hop_timer, pet.frames = False, 0, list(range(24))
    app.pets.append(pet)

walker, sleeper = app.pets
walker.place(205, 18)
sleeper.place(18, 18)
walker.action(7)
sleeper.action(3)
with patch.dict(Pet.tick.__globals__, save=Mock(), settings={}):
    sleeper.dragging = True
    walker.tick()
    assert walker.pos == [205, 18] and len(walker.seq) == 18
    sleeper.dragging = False
    for _ in range(3):
        walker.tick()
        assert walker.pos[0] >= sleeper.pos[0] + desktop["PET_W"]
    assert walker.pos == [174, 18] and walker.seq[0] == 3
    assert sleeper.sleeping and sleeper.pos == [18, 18]
    assert desktop["walk_right"]([205,18], [[1,18], [48,18], [50,220]]) == (204,1)
    sitter = sleeper
    sitter.sleeping, sitter.seq, sitter.last = False, [], 0
    walker.action(7)
    walker.tick()
    assert sitter.seq[:3] == [0,0,3] and not sitter.mirror_wave and walker.mirror_wave
    poses = []
    for _ in range(14):
        sitter.tick()
        poses.append(sitter.last)
    assert poses.count(4) == 4 and poses[-2:] == [2,0] and sitter.pos == [18,18]
    sitter.action(5)
    drawing = sitter.seq[:]
    walker.action(7)
    walker.tick()
    assert sitter.seq == drawing
    for hidden in (False, True):
        sleeper.window.get_visible.return_value = not hidden
        sleeper.place(18, 18 if hidden else 220)
        walker.place(205, 18)
        walker.action(7)
        for _ in range(18):
            walker.tick()
        assert walker.pos == [0, 18]
print("Wayland walking, drag hold, sleeping, visibility and saved positions passed")

# Tall sheets must restore the footprint on completion and cancellation.
for height in (312,468):
    strip=[SimpleNamespace(get_height=lambda:height, index=i) for i in range(64)]
    walker.frames=list(range(24))+strip
    walker.action(4)
    assert walker.hop_index==1 and walker.strip==strip
    if height==468:walker.picture.set_size_request.assert_called_with(156,254)
    for i in range(1,64):
        assert walker.hop_tick()
        walker.picture.set_from_paintable.assert_called_with(strip[i])
    assert not walker.hop_tick() and not walker.hop_timer
    walker.picture.set_size_request.assert_called_with(156,169)
    walker.action(4)
    walker.action(3)
    assert walker.sleeping and not walker.hop_timer
    walker.picture.set_size_request.assert_called_with(156,169)
print("Wayland jump registration, ordered playback and cancellation passed")

with patch.dict(Pet.tick.__globals__,settings={"animationSize.daily":75,"animationSize.jump":150,
                                              "animationSize.meeting":125,"animationSize.tap":-1}):
    before=walker.pos[:]
    walker.pose_size("daily")
    walker.picture.set_size_request.assert_called_with(117,127)
    walker.pose_size("tap")
    walker.picture.set_size_request.assert_called_with(156,169)
    walker.action(4)
    walker.picture.set_size_request.assert_called_with(234,380)
    walker.action(0)
    walker.picture.set_size_request.assert_called_with(156,169)
    assert walker.pos==before
    app.turn=0
    sleeper.origin=sleeper.pos[:]
    with patch.dict(Pet.tick.__globals__,greeting_drawings=Mock(return_value=[(None,60)]*8)):
        meeting=desktop["Meeting"](walker,sleeper)
        walker.picture.set_size_request.assert_called_with(230,230)
        meeting.finish()
        assert walker.pos==before and app.meeting is None
        walker.picture.set_size_request.assert_called_with(156,169)
print("Wayland per-category sizes, invalid settings and idle restoration passed")

rotation=desktop["ExitRotation"]()
for i in range(3):assert rotation.next("occasional",i) is None
assert rotation.next("occasional",3) in desktop["EXITS"]
for i in range(4,93):assert rotation.next("occasional",i) is None
assert rotation.next("occasional",93) in desktop["EXITS"]
assert rotation.next("never",500) is None
rotation=desktop["ExitRotation"]()
last=None
for i in range(10):
    run=[rotation.next("always",i) for _ in desktop["EXITS"]]
    assert run[0]!=last and set(run)==set(desktop["EXITS"])
    last=run[-1]
print("Wayland departure cadence and seven-action rotation passed")

# Use real pack discovery and exercise a switch while a tall hop is in flight.
with tempfile.TemporaryDirectory() as folder:
    root=Path(folder)
    saved={}
    with patch.dict(Pet.tick.__globals__,BASE=root,save=Mock(),settings=saved,
                    PACK_ERRORS=(RuntimeError,ValueError,OSError),jump_drawings=Mock(return_value=[])):
        def fixture(parent,key):
            d=parent/key
            d.mkdir(parents=True)
            (d/"pet.json").write_text('{"id":"'+key+'","displayName":"Test"}')
            for i in range(24):
                (d/f"{i}.png").write_bytes(bytes.fromhex("89504e470d0a1a0a")+bytes(16))
            return d

        for pet in app.pets:
            fixture(root/"Packs",pet.key)
        app.packs=desktop["load"]()
        app.art_style="original"
        switch=desktop["Desktop"].switch_style
        frames=desktop["styled_cast"]
        assert not frames(app.packs,"../Packs") and not frames(app.packs,[])
        for style in list(desktop["STYLES"])[1:]:
            d=fixture(root/"Styles"/style,walker.key)
            walker.hop_timer=9
            switch(app,style)
            assert saved["artStyle"]==style and not walker.hop_timer
            assert walker.art_dir==d and sleeper.art_dir==root/"Packs"/sleeper.key
            assert frames(desktop["load"](),saved["artStyle"])[0][3]==d
            switch(app,"original")
            assert walker.art_dir==root/"Packs"/walker.key
            (d/"23.png").unlink()
            assert not frames(app.packs,style)
print("Wayland style switching, persistence, registration and incomplete pack rejection passed")
