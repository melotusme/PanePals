#!/usr/bin/env python3
"""Local Wayland layer-shell companions. Requires GTK 4 and gtk4-layer-shell."""
import hashlib
import base64
import sys
import re
import tempfile
import urllib.request
import ctypes
import json
import os
import random
import queue
import shutil
import subprocess
import threading
import time
from pathlib import Path

ctypes.CDLL("libgtk4-layer-shell.so.0")
os.environ.setdefault('GSK_RENDERER','cairo')
import gi
gi.require_version("Gtk", "4.0")
gi.require_version("GdkPixbuf", "2.0")
gi.require_version("Gtk4LayerShell", "1.0")
from gi.repository import Gtk, Gdk, GdkPixbuf, GLib, Gtk4LayerShell as Layer

BASE = Path(__file__).resolve().parent
PREF = Path.home()/".config/panepals/settings.json"
START = Path.home()/".config/autostart/io.github.melotusme.PanePals.desktop"
ENTRY = Path.home()/".local/share/applications"/START.name
try:
    settings = json.loads(PREF.read_text())
except (OSError, ValueError):
    settings = {}

def save():
    PREF.parent.mkdir(exist_ok=True, parents=True)
    temp = PREF.with_suffix(".tmp")
    temp.write_text(json.dumps(settings))
    temp.replace(PREF)

def toggle_login():
    if START.exists():
        START.unlink()
    else:
        START.parent.mkdir(exist_ok=True, parents=True)
        shutil.copyfile(ENTRY, START)

def terminal_name():
    return "Herdr" if settings.get("showTerminalLayers") is True else "终端面板"

# Match the two greeting exposure sheets used by the native stage.
GREETINGS = (
    ("greet", (0,9,16,24,28,34,42,58), (206,104,79,32,-5,76,113,138), (9,10,15,3,16,4,8,2)),
    ("forehead", (0,10,18,25,32,43,50,59), (206,119,68,26,-6,96,75,39), (9,10,11,12,2,17,15,8)),
)

ANIMATION_SIZES=(75,100,125,150,200)

def animation_size(group):
    n=settings.get("animationSize."+group)
    return n if n in ANIMATION_SIZES else 100

def greeting_drawings(pet, key, fallback, mirror, width):
    path=pet.art_dir/f"cel-{key}.png"
    try:
        if path.is_symlink() or not path.is_file() or path.stat().st_size>8<<20:
            raise ValueError()
        with path.open("rb") as stream:
            header=stream.read(24)
        w,h=(int.from_bytes(header[i:i+4],"big") for i in (16,20))
        if (header[:8]!=bytes.fromhex("89504e470d0a1a0a") or
                not 384<=w<=2048 or w%4 or h*2!=w):
            raise ValueError()
        sheet=GdkPixbuf.Pixbuf.new_from_file(str(path))
        cells=[]
        size=w//4
        for n in range(8):
            cell=sheet.new_subpixbuf(n%4*size,n//4*size,size,size)
            cell=cell.scale_simple(width,width,GdkPixbuf.InterpType.BILINEAR)
            reach=width/2
            if cell.get_has_alpha():
                pixels=cell.get_pixels()
                stride=cell.get_rowstride()
                right=max(x for y in range(width) for x in range(width)
                          if pixels[y*stride+x*4+3]>=48)
                reach=right+1-width/2
            cells.append((Gdk.Texture.new_for_pixbuf(cell.flip(True) if mirror else cell),reach))
        return cells
    except (GLib.Error,OSError,ValueError):
        return [(pet.frames[i],57*width/PET_W) for i in fallback]

TAPS = (
    (0,2,3,4,16,17,4,2), (1,2,3,16,17,15,2,0), (9,10,15,3,16,4,2,0),
    (0,2,3,4,3,4,3,2), (9,10,11,13,14,11,10,9), (21,22,21,22,21,22,23,23),
    (0,2,1,15,15,1,2,0), (0,18,19,20,19,20,18,2),
)

def tap_pair(x,y):
    if x*x+y*y<.12**2:
        return (7,3)
    if abs(y)<=abs(x)*.41421356:
        return (2,3)
    if abs(x)<=abs(y)*.41421356:
        return (0,1) if y>0 else (5,6)
    return (1,2) if y>0 else (4,5)

STAGE=BASE/"Stage-linux-x64"
EXITS={15:"踩云",16:"骑滑板车",17:"钻花丛",33:"乘纸飞机",34:"坐泡泡",35:"乘星星列车",36:"钻魔术帽"}

def stage_available():
    # Older script-only installations keep the original meeting behaviour.
    return os.uname().machine=="x86_64" and STAGE.is_file() and not STAGE.is_symlink() and os.access(STAGE,os.X_OK)

class ExitRotation:
    def __init__(self):
        self.count=0
        self.last_time=None
        self.last=None
        self.deck=[]

    def next(self,frequency,now):
        if frequency=="never":return None
        self.count+=1
        if frequency!="always" and (self.count<4 or
                (self.last_time is not None and now-self.last_time<90)):
            return None
        self.count=0
        self.last_time=now
        if not self.deck:
            self.deck=list(EXITS)
            random.shuffle(self.deck)
            if self.deck[-1]==self.last:
                self.deck[0],self.deck[-1]=self.deck[-1],self.deck[0]
        self.last=self.deck.pop()
        return self.last

class Departure:
    """A bounded pipe to the same premultiplied RGBA renderer used on Mac."""
    def __init__(self,pair,kind):
        self.pair=pair
        first=pair[0]
        self.app=first.app
        self.frames=queue.Queue(maxsize=2)
        self.done=threading.Event()
        paths=[p.art_dir for p in pair]
        try:
            self.process=subprocess.Popen([STAGE,"play",str(kind),*paths],stdout=subprocess.PIPE)
        except OSError:
            return
        self.app.meeting=self
        for pet in pair:
            if pet.hop_timer:
                pet.action(0)
                pet.seq=[]
        w=self.window=Gtk.ApplicationWindow(application=self.app)
        w.set_decorated(False)
        w.add_css_class("pet")
        Layer.init_for_window(w)
        Layer.set_namespace(w,"panepals-departure")
        Layer.set_layer(w,Layer.Layer.TOP)
        Layer.set_exclusive_zone(w,0)
        Layer.set_keyboard_mode(w,Layer.KeyboardMode.NONE)
        for edge in (Layer.Edge.RIGHT,Layer.Edge.BOTTOM):Layer.set_anchor(w,edge,True)
        screen=first.window.get_display().get_monitors().get_item(0).get_geometry()
        right=sum(p.pos[0]+PET_W//2 for p in pair)//len(pair)
        h=min(330*animation_size("exit")//100,screen.height,screen.width*2//3)//2*2
        width=h*3//2
        Layer.set_margin(w,Layer.Edge.RIGHT,max(0,min(right-width//2,screen.width-width)))
        Layer.set_margin(w,Layer.Edge.BOTTOM,max(0,min(first.pos[1],screen.height-h)))
        self.picture=Gtk.Picture()
        self.picture.set_can_shrink(True)
        w.set_child(self.picture)
        w.set_default_size(width,h)
        click=Gtk.GestureClick.new()
        click.set_button(0)
        click.connect("pressed",lambda *_:self.finish())
        self.picture.add_controller(click)
        threading.Thread(target=self.read,daemon=True).start()
        GLib.timeout_add(33,self.show_frame)

    def read(self):
        try:
            with self.process.stdout as stream:
                while not self.done.is_set():
                    data=stream.read(864*576*4)
                    if len(data)!=864*576*4:break
                    while not self.done.is_set():
                        try:
                            self.frames.put(data,timeout=.1)
                            break
                        except queue.Full:pass
        finally:
            self.process.wait()
            self.done.set()

    def show_frame(self):
        if self.app.meeting is not self:return False
        try:
            data=self.frames.get_nowait()
        except queue.Empty:
            if not self.done.is_set():return True
            self.finish()
            return False
        texture=Gdk.MemoryTexture.new(864,576,Gdk.MemoryFormat.R8G8B8A8_PREMULTIPLIED,GLib.Bytes.new(data),864*4)
        self.picture.set_paintable(texture)
        if not self.window.get_visible():
            self.window.present()
            for pet in self.pair:pet.window.set_visible(False)
        return True

    def finish(self):
        if self.app.meeting is not self:return
        self.app.meeting=None
        self.done.set()
        if self.process.poll() is None:self.process.terminate()
        self.window.destroy()
        for pet in self.pair:
            pet.picture.set_from_paintable(pet.frames[0])
            pet.last=0
            pet.window.present()

class Meeting:
    def __init__(self,host,guest):
        self.app=host.app
        self.pair=(host,guest)
        self.origins=(host.pos,guest.origin)
        self.height=host.pos[1]
        if self.app.turn>=len(GREETINGS):
            self.pair=self.pair[::-1]
            self.origins=self.origins[::-1]
        key,self.ticks,self.gaps,fallback=GREETINGS[self.app.turn%len(GREETINGS)]
        self.app.turn=(self.app.turn+1)%(2*len(GREETINGS))
        monitor=host.window.get_display().get_monitors().get_item(0).get_geometry()
        width=min(184*animation_size("meeting")//100,monitor.width*2//5,monitor.height)
        self.sheets=[greeting_drawings(p,key,fallback,i==1,width) for i,p in enumerate(self.pair)]
        self.height=min(self.height,monitor.height-width)
        self.gaps=[g*width/918 for g in self.gaps]
        self.timer=0
        self.frame=0
        margin=round(width*.73)
        self.center=max(margin,min(host.pos[0]+(PET_W-width)//2,monitor.width-margin-width))
        for p in self.pair:
            p.action(0)
            p.seq=[]
            p.picture.set_size_request(width,width)
            p.picture.set_pixel_size(width)
        self.app.meeting=self
        self.step()

    def step(self):
        n=self.frame
        if n==8:
            self.timer=0
            self.finish()
            if stage_available():
                kind=self.app.exits.next(settings.get("exitFrequency"),time.monotonic())
                if kind is not None:Departure(self.pair,kind)
            return False
        for i,p in enumerate(self.pair):
            texture,reach=self.sheets[i][n]
            right=round(self.center+(1-2*i)*(reach+self.gaps[n]))
            Layer.set_margin(p.window,Layer.Edge.RIGHT,right)
            Layer.set_margin(p.window,Layer.Edge.BOTTOM,self.height)
            p.picture.set_from_paintable(texture)
        self.frame+=1
        duration=(self.ticks+(78,))[n+1]-self.ticks[n]
        self.timer=GLib.timeout_add(round(duration*1000/30),self.step)
        return False

    def finish(self):
        if self.timer:
            GLib.source_remove(self.timer)
        for p,origin in zip(self.pair,self.origins):
            p.place(*origin)
            p.pose_size()
            p.picture.set_from_paintable(p.frames[0])
            p.last=0
        self.app.meeting=None

PET_W, PET_H = 156, 169

def walk_right(pos, peers):
    # Layer-shell measures x from the right edge. Only smaller x is ahead.
    x,y=pos
    dest=max(0,x-12)
    ahead=((px+PET_W,i) for i,(px,py) in enumerate(peers) if px<=x and abs(py-y)<PET_H)
    limit,index=max(ahead,default=(0,None))
    return min(x,max(dest,limit)), index if limit>dest else None

def free_spot(pos, peers, screen):
    def free(x,y):
        return all(abs(x-px)>=PET_W or abs(y-py)>=PET_H for px,py in peers)
    x,y=pos
    if free(x,y):
        return pos
    candidates=[]
    for px,py in peers:
        for a,b in ((px-PET_W,y),(px+PET_W,y),(x,py-PET_H),(x,py+PET_H)):
            if 0<=a<=screen.width-172 and 0<=b<=screen.height-210 and free(a,b):
                candidates.append([a,b])
    return min(candidates,key=lambda p:(p[0]-x)**2+(p[1]-y)**2,default=pos)

class Pet:
    def __init__(self, app, i):
        self.index=i
        self.key,self.name,self.frames,self.art_dir = app.packs[i]
        self.app=app
        self.window=w=Gtk.ApplicationWindow(application=app,title=self.name)
        w.set_decorated(False)
        w.set_resizable(False)
        w.add_css_class("pet")
        Layer.init_for_window(w)
        Layer.set_namespace(w,"panepals-"+self.key)
        Layer.set_layer(w,Layer.Layer.TOP)
        Layer.set_exclusive_zone(w,0)
        Layer.set_keyboard_mode(w,Layer.KeyboardMode.NONE)
        for edge in (Layer.Edge.RIGHT,Layer.Edge.BOTTOM):
            Layer.set_anchor(w,edge,True)
        self.picture=Gtk.Image.new_from_paintable(self.frames[0])
        self.picture.set_pixel_size(PET_W)
        self.picture.set_size_request(PET_W,PET_H)
        self.picture.set_tooltip_text(self.name+" · 单击互动，拖动移动，右键菜单")
        w.set_child(self.picture)
        self.drag=Gtk.GestureDrag.new()
        self.drag.connect("drag-begin",self.begin)
        self.drag.connect("drag-update",self.move)
        self.drag.connect("drag-end",self.end)
        self.drag.connect("cancel",self.cancel_drag)
        self.picture.add_controller(self.drag)
        self.menu_click=Gtk.GestureClick.new()
        self.menu_click.set_button(3)
        self.menu_click.connect("pressed",self.menu)
        self.picture.add_controller(self.menu_click)
        self.pop=Gtk.Popover()
        self.pop.set_parent(self.picture)
        self.pop.set_position(Gtk.PositionType.TOP)
        self.pos=settings.get(self.key,[18+i*PET_W,18])
        self.place(*self.pos)
        self.sleeping=False
        self.dragging=False
        self.hop_timer=0
        self.action(0)
        GLib.timeout_add(100,self.tick)

    def place(self,x,y):
        monitor=self.window.get_display().get_monitors().get_item(0).get_geometry()
        self.pos=[max(0,min(round(x),monitor.width-172)),max(0,min(round(y),monitor.height-210))]
        Layer.set_margin(self.window,Layer.Edge.RIGHT,self.pos[0])
        Layer.set_margin(self.window,Layer.Edge.BOTTOM,self.pos[1])

    def pose_size(self,group=None,tall=False):
        # Only the surface moves. Saved coordinates always describe idle.
        screen=self.window.get_display().get_monitors().get_item(0).get_geometry()
        scale=animation_size(group)/100 if group else 1
        scale=min(scale,screen.width/PET_W,screen.height/PET_H)
        width=round(PET_W*scale)
        height=round(PET_H*scale*(1.5 if tall else 1))
        height=min(height,screen.height-self.pos[1] if tall else screen.height)
        self.picture.set_pixel_size(width)
        self.picture.set_size_request(width,height)
        right=self.pos[0]+(PET_W-width)//2
        Layer.set_margin(self.window,Layer.Edge.RIGHT,max(0,min(right,screen.width-width)))
        Layer.set_margin(self.window,Layer.Edge.BOTTOM,min(self.pos[1],screen.height-height))

    def neighbours(self):
        return [p for p in self.app.pets if p is not self and p.window.get_visible()]

    def make_room(self):
        screen=self.window.get_display().get_monitors().get_item(0).get_geometry()
        spot=free_spot(self.pos,[p.pos for p in self.neighbours()],screen)
        if spot!=self.pos:
            self.place(*spot)
            settings[self.key]=self.pos
            save()

    def toggle_visible(self):
        if not self.window.get_visible():
            self.make_room()
        self.window.set_visible(not self.window.get_visible())

    def begin(self,g,x,y):
        if self.app.meeting:
            self.app.meeting.finish()
        if self.hop_timer:
            GLib.source_remove(self.hop_timer)
            self.hop_timer=0
            self.picture.set_size_request(PET_W,PET_H)
            self.picture.set_from_paintable(self.frames[0])
        self.pose_size()
        self.dragging=True
        self.touch=(x/max(1,self.picture.get_width())-.5,.5-y/max(1,self.picture.get_height()))
        self.origin=self.pos
        self.moved=False

    def move(self,g,x,y):
        if abs(x)+abs(y)>4:
            self.moved=True
            # Coordinates are local to the moving surface.
            self.place(self.pos[0]-x,self.pos[1]-y)
            other=self.partner()
            for p in self.app.pets:
                if other and p in (self,other):
                    p.picture.add_css_class("invited")
                else:
                    p.picture.remove_css_class("invited")

    def partner(self):
        visible=[p for p in self.app.pets if p.window.get_visible()]
        if len(visible)==2 and self in visible:
            other=next(p for p in visible if p is not self)
            if abs(self.pos[0]-other.pos[0])<=52 and abs(self.pos[1]-other.pos[1])<=69:
                return other
        return None

    def unlight(self):
        for p in self.app.pets:
            p.picture.remove_css_class("invited")

    def cancel_drag(self,*args):
        self.unlight()
        if self.dragging:
            self.dragging=False
            self.place(*self.origin)
            self.moved=False

    def end(self,g,x,y):
        if not self.dragging:
            return
        self.dragging=False
        self.unlight()
        if self.moved:
            other=self.partner()
            if other:
                Meeting(other,self)
                return
            self.make_room()
            settings[self.key]=self.pos
            save()
            screen=self.window.get_display().get_monitors().get_item(0).get_geometry()
            right,bottom=self.pos
            edges=(screen.width-172-right,right,screen.height-210-bottom,bottom)
            if min(edges)<=14:
                self.edge(edges.index(min(edges)))
        elif not self.sleeping and random.randrange(2):
            dx,dy=self.touch
            self.react(random.choice(tap_pair(dx,dy)),dx<0)
        elif self.sleeping:
            self.action(0)
        else:
            self.action(1)
            self.pose_group="tap"

    def edge(self,side):
        screen=self.window.get_display().get_monitors().get_item(0).get_geometry()
        x,y=self.pos
        self.place(*((screen.width-172,y),(0,y),(x,screen.height-210),(x,0))[side])
        settings[self.key]=self.pos
        save()
        self.react((3,3,0,4)[side],side==1 or (side>=2 and x<screen.width/2-78),"screen")

    def react(self,kind,mirror,group="tap"):
        self.action(0)
        self.seq=[]
        self.pose_size(group)
        frames=jump_drawings(self.art_dir,kind,mirror)
        if not frames:
            frames=[self.frames[i] for i in TAPS[kind]]
            if mirror:
                frames=[Gdk.Texture.new_for_pixbuf(Gdk.pixbuf_get_from_texture(im).flip(True)) for im in frames]
        self.strip=[im for im,duration in zip(frames,(3,3,3,3,4,3,3,4)) for _ in range(duration)]
        self.hop_index=0
        self.hop_tick()
        self.hop_timer=GLib.timeout_add(40,self.hop_tick)

    def action(self,n):
        sequences=[
          [3,3,4,4,3,3,4,4], [1,2,2]+[5]*15+[2]*3, [8]*20,
          [6]*10+[7], [15,15,16,17,17,17,16,15,15,2,2],
          [21]*6+[22]*4+[21]*4+[22]*4+[23]*17,
          [18]*5+[19]*6+[20]*5+[19]*4+[20]*8,
          list(range(9,15))*3]
        if self.hop_timer:
            GLib.source_remove(self.hop_timer)
            self.hop_timer=0
            self.picture.set_size_request(PET_W,PET_H)
        self.sleeping=n==3
        self.pose_group="jump" if n==4 else "daily"
        self.mirror_wave=False
        self.seq=sequences[n]
        self.next_event=time.monotonic()+random.uniform(24,50)
        self.blink=time.monotonic()+random.uniform(1.7,3.2)
        self.smile_until=0
        self.last=-1
        if n==4 and len(self.frames)==24+64:
            self.seq=[]
            self.strip=self.frames[24:]
            self.pose_size("jump",self.strip[0].get_height()==468)
            self.hop_index=0
            self.hop_tick()
            self.hop_timer=GLib.timeout_add(40,self.hop_tick)

    def hop_tick(self):
        if self.hop_index>=len(self.strip):
            self.hop_timer=0
            self.pose_size()
            self.picture.set_from_paintable(self.frames[0])
            self.last=0
            return False
        self.picture.set_from_paintable(self.strip[self.hop_index])
        self.hop_index+=1
        return True

    def wave_back(self):
        if (self.sleeping or self.dragging or self.hop_timer or self.seq or self.last not in (0,1,2)
                or (self.app.meeting and self in self.app.meeting.pair)):
            return
        self.action(0)
        self.mirror_wave=self.key=="sprout"
        self.seq=[0,0,3,3,4,4,3,4,4,3,2,2,2]

    def tick(self):
        if self.dragging or (self.app.meeting and self in self.app.meeting.pair):
            return True
        if self.hop_timer or not self.window.get_visible():
            return True
        now=time.monotonic()
        group=self.pose_group if self.seq or self.sleeping else None
        if self.seq:
            if 9<=self.seq[0]<=14 and any(p.dragging for p in self.app.pets):
                return True
            pose=self.seq.pop(0)
            if 9<=pose<=14:
                peers=self.neighbours()
                x,blocker=walk_right(self.pos,[p.pos for p in peers])
                self.place(x,self.pos[1])
                if blocker is not None:
                    peers[blocker].wave_back()
                    self.action(0)
                    self.mirror_wave=self.key!="sprout"
                    pose=0
                if blocker is not None or not self.seq:
                    settings[self.key]=self.pos
                    save()
        elif self.sleeping:
            pose=7
        elif now>self.next_event:
            self.action(random.choice([0,1,2,4,5,6]))
            return True
        elif now<self.smile_until:
            pose=2
        elif now>=self.blink:
            pose=random.choice((1,1,2))
            if pose==2:
                self.smile_until=now+.55
            self.blink=now+random.uniform(1.7,3.2)
        else:
            pose=0
        if group or self.last!=pose or getattr(self,"draw_group",None):
            self.pose_size(group)
            self.draw_group=group
        if self.last!=pose:
            frame=self.frames[pose]
            if self.mirror_wave and pose in (3,4):
                frame=Gdk.Texture.new_for_pixbuf(Gdk.pixbuf_get_from_texture(frame).flip(True))
            self.picture.set_from_paintable(frame)
            self.last=pose
        return True

    def menu(self,*args):
        if self.app.meeting:
            self.app.meeting.finish()
        box=Gtk.Box(orientation=Gtk.Orientation.VERTICAL,spacing=1)
        def section(name,parent=box):
            group=Gtk.Expander(label=name)
            child=Gtk.Box(orientation=Gtk.Orientation.VERTICAL,spacing=1)
            group.set_child(child)
            parent.append(group)
            return child
        target=section("日常动作")
        def item(title,fn):
            b=Gtk.Button(label=title)
            b.add_css_class("flat")
            b.connect("clicked",lambda *_:(self.pop.popdown(),fn()))
            target.append(b)
        labels=["挥挥手","打招呼","送颗心","睡一会儿","跳一跳","画给你看","捉迷藏","走几步"]
        for i in (7,4,6,0,1,2,5,3):
            if i in (0,3):target.append(Gtk.Separator())
            item(labels[i],lambda i=i:self.action(i))
        target=section("屏幕边缘")
        for side,label in enumerate(("左侧 · 向右挥手","右侧 · 向左挥手","上沿 · 接星","下沿 · 踢星")):
            item(label,lambda side=side:self.edge(side))
        if stage_available():
            target=section("预览退场")
            for kind,label in EXITS.items():
                item(label,lambda k=kind:Departure([self]+self.neighbours()[:1],k))
            target=section("退场频率")
            def choose_rate(value):
                settings["exitFrequency"]=value
                save()
            for value,label in (("occasional","偶尔 · 每 4 场，至少间隔 90 秒"),("always","每次"),("never","关闭")):
                item(("✓ " if settings.get("exitFrequency","occasional")==value else "")+label,lambda v=value:choose_rate(v))
        sizes=section("大小设置",section("外观与配置"))
        groups=[("daily","日常动作"),("jump","跳一跳"),("tap","点击回应"),
                ("meeting","双人相遇"),("screen","屏幕边缘")]
        if stage_available():groups.append(("exit","退场"))
        def select_size(key,value):
            settings["animationSize."+key]=value
            save()
        for key,label in groups:
            selected=animation_size(key)
            target=section(f"{label} · {selected}%",sizes)
            for n in ANIMATION_SIZES:
                item(("✓ " if selected==n else "")+f"{n}%"+(" · 跟随待机（默认）" if n==100 else ""),
                     lambda key=key,n=n:select_size(key,n))
        def reset_sizes():
            for key,_ in groups:settings.pop("animationSize."+key,None)
            save()
        target=sizes
        item("所有动画恢复 100%",reset_sizes)
        target=section("切换画风 · "+STYLES[self.app.art_style])
        for key,label in STYLES.items():
            if style_dirs(self.app.packs,key):
                item(("✓ " if key==self.app.art_style else "")+label,
                     lambda key=key:self.app.switch_style(key))
        item("打开画风目录",open_styles)
        target=section("角色与形象")
        for other in self.app.pets:
            if other is not self:
                item(("隐藏 · " if other.window.get_visible() else "显示 · ")+other.name,other.toggle_visible)
        item("打开形象目录（重启载入）", lambda:subprocess.Popen(["xdg-open",str(BASE/"Packs")]))
        target=section("设置与提醒")
        item(("✓ " if settings.get("auto",True) else "")+"后台自动更新 · "+VERSION,self.app.toggle_updates)
        item("回到右下角",self.app.reset)
        item(("✓ " if settings.get("showTerminalLayers") is True else "")+"显示终端层级",self.app.toggle_layers)
        item(("✓ " if settings.get("herdr",False) else "")+terminal_name()+" 桌宠提醒",self.app.toggle)
        item(("✓ " if START.exists() else "")+"登录时启动",toggle_login)
        target=box
        item("退出 PanePals",self.app.quit)
        self.pop.set_child(box)
        self.pop.popup()

class Desktop(Gtk.Application):
    def switch_style(self,key):
        if key==self.art_style:
            return
        cast=styled_cast(self.packs,key)
        if not cast:
            error=Gtk.MessageDialog(transient_for=self.pets[0].window, modal=True,
                message_type=Gtk.MessageType.WARNING,buttons=Gtk.ButtonsType.OK,
                text="无法载入这套画风，请检查本地形象文件。已保留当前画风。")
            error.connect("response",lambda d,*_:d.destroy())
            error.present()
            return
        if self.meeting:
            self.meeting.finish()
        self.packs=cast
        for pet,(_,_,frames,art_dir) in zip(self.pets,cast):
            pet.frames,pet.art_dir=frames,art_dir
            pet.action(0)
            pet.strip=[]
            pet.picture.set_from_paintable(frames[0])
        self.art_style=settings["artStyle"]=key
        save()

    def do_activate(self):
        if hasattr(self,"pets"):
            for pet in self.pets:
                pet.make_room()
                pet.window.present()
            return
        if not Layer.is_supported():
            raise RuntimeError("Wayland layer shell unavailable")
        style=Gtk.CssProvider()
        style.load_from_data(b"window.pet image.invited { filter:brightness(1.65); } window.pet { background: transparent; box-shadow:none; } .notice {background:#e2f6ed;color:#164936;border-radius:15px;padding:12px;font-weight:bold;}")
        Gtk.StyleContext.add_provider_for_display(Gdk.Display.get_default(),style,Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
        self.meeting=None
        self.exits=ExitRotation()
        self.turn=0
        self.packs=load()
        if not self.packs:
            print("请先在本机 Packs 目录安装形象包。")
            self.quit()
            return
        self.art_style=settings.get("artStyle","original")
        restored=styled_cast(self.packs,self.art_style)
        if restored:
            self.packs=restored
        else:
            self.art_style="original"
        self.pets=[Pet(self,i) for i in range(len(self.packs))]
        for p in self.pets:
            p.make_room()
            p.window.present()
        self.toast=Gtk.ApplicationWindow(application=self)
        self.toast.set_decorated(False)
        self.toast.add_css_class("pet")
        Layer.init_for_window(self.toast)
        Layer.set_namespace(self.toast,"panepals-notice")
        Layer.set_layer(self.toast,Layer.Layer.OVERLAY)
        for edge in (Layer.Edge.BOTTOM,Layer.Edge.RIGHT):Layer.set_anchor(self.toast,edge,True)
        self.button=Gtk.Button()
        self.button.add_css_class("notice")
        self.button.connect("clicked",self.jump)
        box=Gtk.Box()
        box.append(self.button)
        close=Gtk.Button(label="×")
        close.connect("clicked",lambda *_: self.toast.set_visible(False))
        box.append(close)
        self.toast.set_child(box)
        threading.Thread(target=updates,args=(self,),daemon=True).start()
        threading.Thread(target=self.watch,daemon=True).start()

    def reset(self):
        for p in self.pets:
            p.place(18+p.index*PET_W,18)
        for p in self.pets:
            p.make_room()
            settings[p.key]=p.pos
        save()

    def toggle_updates(self):
        settings["auto"]=not settings.get("auto",True)
        save()

    def toggle(self):
        settings["herdr"]=not settings.get("herdr",False)
        save()
        self.toast.set_visible(False)

    def toggle_layers(self):
        settings["showTerminalLayers"]=settings.get("showTerminalLayers") is not True
        save()
        if hasattr(self,"notice_status"):self.refresh_notice()

    def refresh_notice(self):
        message="做好啦，来看看吧  ↗" if self.notice_status=="done" else "等你来确认一下  ↗"
        self.button.set_label(terminal_name()+" · "+message)

    def jump(self,*args):
        self.toast.set_visible(False)
        subprocess.Popen(["herdr","agent","focus",self.pane],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)

    def notify(self,pane,status):
        if not settings.get("herdr"):return False
        pet=self.pets[1] if len(self.pets)>1 and self.pets[1].window.get_visible() else self.pets[0]
        if not pet.sleeping:pet.action(4 if status=="done" else 0)
        self.pane=pane
        self.notice_status=status
        self.refresh_notice()
        Layer.set_margin(self.toast,Layer.Edge.RIGHT,max(0,pet.pos[0]-30))
        Layer.set_margin(self.toast,Layer.Edge.BOTTOM,pet.pos[1]+175)
        self.toast.present()
        return False

    def watch(self):
        old=None
        while True:
            time.sleep(3)
            if not settings.get("herdr") or not (Path.home()/".config/herdr/herdr.sock").is_socket():
                old=None
                continue
            try:
                data=json.loads(subprocess.check_output(["herdr","agent","list"],timeout=2,stderr=subprocess.DEVNULL))
                latest={a["pane_id"]:(a["agent_status"],a.get("completion_seq")) for a in data.get("result",data)["agents"]}
                if old is not None:
                    for pane,(status,seq) in latest.items():
                        before=old.get(pane,(None,None))
                        if seq is not None and pane in old and before[1]!=seq and status=="idle":
                            GLib.idle_add(self.notify,pane,"done")
                        elif status!=before[0] and status in ("done","blocked"):
                            GLib.idle_add(self.notify,pane,status)
                old=latest
            except (OSError,ValueError,KeyError,TypeError,subprocess.SubprocessError):
                old=None

VERSION="@VERSION@"
PUBLIC_KEY=b"""-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAO3q9VcGeLhISq6MHf1P6JCcZA1VCFyGPXfO41F8RDUE=
-----END PUBLIC KEY-----
"""
ASSET="panepals.py"

def jump_drawings(folder,tap=None,mirror=False):
    drawings=[]
    height=None
    try:
        for page in range(8 if tap is None else 1):
            path=folder/(f"hop-{page}.png" if tap is None else f"cel-tap-{tap}.png")
            if path.is_symlink() or not path.is_file() or path.stat().st_size>4<<20:
                return []
            with path.open("rb") as stream:
                header=stream.read(24)
            if height is None:
                height=468 if tap is None and int.from_bytes(header[20:24],"big")==936 else 312
            if (header[:8]!=bytes.fromhex("89504e470d0a1a0a")
                    or int.from_bytes(header[16:20],"big")!=1152
                    or int.from_bytes(header[20:24],"big")!=2*height):
                return []
            sheet=GdkPixbuf.Pixbuf.new_from_file(str(path))
            if sheet.get_width()!=1152 or sheet.get_height()!=2*height:
                return []
            for i in range(8):
                cell=sheet.new_subpixbuf(i%4*288,i//4*height,288,height)
                if cell.get_has_alpha():
                    sample=cell.scale_simple(32,32,GdkPixbuf.InterpType.BILINEAR)
                    if max(sample.get_pixels()[3::4])<32:
                        return []
                drawings.append(Gdk.Texture.new_for_pixbuf(cell.flip(True) if mirror else cell))
    except (GLib.Error,OSError,ValueError):
        return []
    return drawings

STYLES={"original":"暖彩绘本","clay":"黏土定格","felt":"羊毛毡",
        "cardboard":"纸板箱","crochet":"钩织玩偶","fabric":"布偶拼布"}
PACK_ERRORS=(GLib.Error,OSError,KeyError,TypeError,ValueError)

def open_styles():
    root=BASE/"Styles"
    root.mkdir(exist_ok=True,mode=0o700)
    subprocess.Popen(["xdg-open",str(root)])

def read_pack(d):
    if d.is_symlink() or not d.is_dir() or not re.fullmatch("[a-z0-9][a-z0-9_-]{0,63}",d.name):
        raise ValueError()
    meta=d/"pet.json"
    if not meta.is_file() or meta.is_symlink() or meta.stat().st_size>65536:
        raise ValueError()
    info=json.loads(meta.read_text())
    name=info["displayName"]
    if info["id"]!=d.name or not isinstance(name,str) or not 0<len(name)<=40:
        raise ValueError()
    images=[]
    for i in range(24):
        path=d/f"{i}.png"
        if path.is_symlink() or not path.is_file() or path.stat().st_size>4<<20:
            raise ValueError()
        with path.open("rb") as f:
            header=f.read(24)
        if header[:8]!=bytes.fromhex("89504e470d0a1a0a") or max(int.from_bytes(header[p:p+4],"big") for p in (16,20))>1024:
            raise ValueError()
        images.append(Gdk.Texture.new_from_filename(str(path)))
    images.extend(jump_drawings(d))
    return d.name,name,images,d

def style_dirs(packs,key):
    if not isinstance(key,str) or key not in STYLES:
        return None
    root=BASE/"Styles"
    folder=root/key
    if key!="original" and (root.is_symlink() or folder.is_symlink() or not folder.is_dir()):
        return None
    dirs=[]
    found=key=="original"
    for ident,_,_,_ in packs:
        variant=folder/ident
        if key!="original" and variant.exists():
            if variant.is_symlink() or not variant.is_dir():
                return None
            found=True
            dirs.append(variant)
        else:
            base=BASE/"Packs"/ident
            dirs.append(BASE/"sprout" if ident=="sprout" and not base.exists() else base)
    return dirs if found else None

def styled_cast(packs,key):
    dirs=style_dirs(packs,key)
    if not dirs:
        return None
    try:
        return [pack if pack[3]==d else read_pack(d) for pack,d in zip(packs,dirs)]
    except PACK_ERRORS:
        return None

def load():
    packs=[]
    folder=BASE/"Packs"
    folder.mkdir(exist_ok=True,mode=0o700)
    for d in sorted(folder.iterdir())+[BASE/"sprout"]:
        if d.parent==BASE and packs:
            break
        try:
            packs.append(read_pack(d))
        except PACK_ERRORS:
            continue
    return packs

def fetch(name):
    url="https://github.com/melotusme/PanePals/releases/latest/download/"+name
    with urllib.request.urlopen(url,timeout=60) as response:
        if not response.url.startswith("https://"):
            raise ValueError()
        return response.read(2<<20)

def verify(folder,release,data):
    entry=release["assets"][ASSET]
    digest=hashlib.sha256(data).hexdigest()
    if digest!=entry["sha256"]:
        return False
    (folder/"key").write_bytes(PUBLIC_KEY)
    (folder/"sig").write_bytes(base64.b64decode(entry["signature"],validate=True))
    (folder/"msg").write_bytes(chr(10).join([ASSET,release["version"],digest]).encode())
    return subprocess.run(["/usr/bin/openssl","pkeyutl","-verify","-rawin","-pubin","-inkey","key","-sigfile","sig","-in","msg"],cwd=folder,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=10).returncode==0

def update(app):
    release=json.loads(fetch("update.json"))
    new=release["version"]
    if not re.fullmatch(r"[0-9]{1,6}[.][0-9]{1,6}[.][0-9]{1,6}",new):
        return
    if tuple(map(int,new.split(".")))<=tuple(map(int,VERSION.split("."))):
        return
    data=fetch(ASSET)
    with tempfile.TemporaryDirectory(dir=BASE) as temp:
        folder=Path(temp)
        if not verify(folder,release,data):
            return
        compile(data,ASSET,"exec")
        stage=folder/ASSET
        stage.write_bytes(data)
        stage.chmod(0o755)
        if settings.get("auto",True):
            stage.replace(BASE/ASSET)
    def restart():
        if app.toast.get_visible():
            return True
        os.execv(sys.executable,[sys.executable,str(BASE/ASSET)])
    GLib.timeout_add_seconds(3,restart)

def updates(app):
    time.sleep(30)
    while True:
        try:
            if settings.get("auto",True):
                update(app)
        except (OSError,ValueError,TypeError,KeyError,subprocess.SubprocessError,SyntaxError):
            pass
        time.sleep(21600)

if __name__=="__main__":
    if "--verify" in sys.argv:
        print(VERSION,len(load()),"packs")
        if len(sys.argv)>2:
            with tempfile.TemporaryDirectory() as tmp:
                release=json.loads(Path(sys.argv[2]).read_text())
                data=Path(__file__).read_bytes()
                assert verify(Path(tmp),release,data)
                assert not verify(Path(tmp),release,data+b"x")
        sys.exit(0)
    raise SystemExit(Desktop(application_id="io.github.melotusme.PanePals").run(None))
