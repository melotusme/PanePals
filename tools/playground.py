"""Build the two transparent playground passes with Blender 4.5 (bpy).
Run from the project root with uv run --python 3.11 --with bpy==4.5.3 python tools/playground.py.
Camera coordinates match project(), celStep() and celChute() in play.
Only the resulting scenery is embedded. No character input is used.
"""
from pathlib import Path
from math import pi, sin, cos, sqrt
import bpy
from mathutils import Vector

bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene
scene.render.engine = 'CYCLES'
scene.cycles.samples = 24
scene.cycles.use_denoising = True
scene.cycles.max_bounces = 4
scene.render.film_transparent = True
scene.render.use_stamp = False
for key in dir(scene.render):
    if key.startswith("use_stamp_"):
        setattr(scene.render, key, False)
scene.render.resolution_x = 1728
scene.render.resolution_y = 1152
scene.render.resolution_percentage = 100
scene.render.image_settings.file_format = 'PNG'
scene.render.image_settings.color_mode = 'RGBA'
scene.view_settings.view_transform = 'AgX'
scene.view_settings.look = 'AgX - High Contrast'
scene.world = bpy.data.worlds.new('Skylight')
scene.world.color = (.33, .40, .54)
near = set()


def point(x, y, z):
    return Vector(((x - 432) / 100, y / 100, z / 100))


def aim(obj, target):
    obj.rotation_euler = (target - obj.location).to_track_quat('-Z', 'Y').to_euler()


bpy.ops.object.camera_add(location=(0, -sqrt(.84) * 20, .4 * 20))
cam = scene.camera = bpy.context.object
aim(cam, Vector((0, 0, 0)))
cam.location.z += 2.42
cam.data.type = 'ORTHO'
cam.data.ortho_scale = 8.64


def light(loc, power, size, color):
    bpy.ops.object.light_add(type='AREA', location=loc)
    lamp = bpy.context.object
    lamp.data.energy = power
    lamp.data.shape = 'DISK'
    lamp.data.size = size
    lamp.data.color = color
    aim(lamp, Vector((0, 0, .7)))


light((-4.5, -4.0, 8.5), 1050, 3.5, (1, .83, .63))
light((3.5, 3.7, 5), 790, 3, (1, .95, .83))
light((3, -4, 3), 140, 5, (.70, .87, 1))


def paint(name, rgb, rough=.31):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    p = m.node_tree.nodes.get('Principled BSDF')
    p.inputs['Base Color'].default_value = (*rgb, 1)
    p.inputs['Roughness'].default_value = rough
    p.inputs['Coat Weight'].default_value = .22
    return m


pool = paint('Deep teal', (.012, .245, .27))
mint = paint('Sea glass', (.033, .61, .56))
melon = paint('Watermelon', (.96, .102, .049))
apricot = paint('Apricot', (1, .40, .052))
honey = paint('Golden slide', (1, .61, .108), .27)
vanilla = paint('Vanilla', (1, .87, .54))
lawn = paint('Grass', (.33, .69, .30), .62)
leaf = paint('Fern', (.06, .39, .16), .55)
berry = paint('Blossom', (1, .30, .32))


def finish(obj, mat, edge=0, front=False):
    obj.data.materials.append(mat)
    if front:
        near.add(obj)
    if edge:
        mod = obj.modifiers.new('Soft edges', 'BEVEL')
        mod.width = edge / 100
        mod.segments = 5
        mod.harden_normals = True
        obj.modifiers.new('Normals', 'WEIGHTED_NORMAL')
    else:
        for face in obj.data.polygons:
            face.use_smooth = True
    return obj


def block(pos, dims, mat, edge=4, front=False):
    bpy.ops.mesh.primitive_cube_add(size=1, location=point(*pos))
    obj = bpy.context.object
    obj.dimensions = Vector(dims) / 100
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    return finish(obj, mat, edge, front)


def ball(pos, dims, mat, front=False):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=32, ring_count=16, location=point(*pos))
    obj = bpy.context.object
    obj.scale = Vector(dims) / 100
    return finish(obj, mat, front=front)


def rod(a, b, radius, mat, front=False):
    a, b = point(*a), point(*b)
    bpy.ops.mesh.primitive_cylinder_add(vertices=40, radius=radius/100,
                                       depth=(b-a).length, location=(a+b)/2)
    obj = bpy.context.object
    obj.rotation_euler = (b-a).to_track_quat('Z', 'Y').to_euler()
    return finish(obj, mat, min(3, radius*.4), front)


def step(i):
    return 76 + 46*i, -9 + 8*i, 3 + 27*i


def path(t):
    u = t*t*(3-2*t)
    return 408 + 292*t, 39 - 43*u, 165 - 148*u


def chute(offset, width, low, high, mat, front=False):
    # One lane with a level runout. Keep both walls parallel all the way.
    vertices, faces = [], []
    knots = [path(i/64) for i in range(65)] + [(723, -4, 17)]
    for i, (x, y, z) in enumerate(knots):
        for d, h in [(-1, low), (1, low), (1, high), (-1, high)]:
            vertices.append(point(x, y+offset+width*d/2, z+h))
        if i:
            for j in range(4):
                a, b = (i-1)*4+j, (i-1)*4+(j+1)%4
                faces.append((a, b, b+4, a+4))
    last = 4*(len(knots)-1)
    faces.extend([(3, 2, 1, 0), tuple(range(last, last+4))])
    mesh = bpy.data.meshes.new('Moulded track')
    mesh.from_pydata(vertices, [], faces)
    mesh.update()
    obj = bpy.data.objects.new('Slide', mesh)
    scene.collection.objects.link(obj)
    finish(obj, mat, min(5, width*.42, .45*(high-low)), front)


# Turf underneath the first step, waiting area and exit.
for x, y, w, depth in [(226, 24, 206, 126), (476, 7, 280, 135), (714, -6, 124, 106)]:
    ball((x, y, -10), (w, depth, 13), lawn)
for x, y in [(56, 55), (273, -69), (520, 79), (794, 30)]:
    for side in (-1, 0, 1):
        obj = ball((x+side*9, y, 11), (7, 6, 17-abs(side)*4), leaf)
        obj.rotation_euler.y = side*.72
    for n in range(5):
        a = n*2*pi/5
        ball((x+7*cos(a), y-7, 26+7*sin(a)), (5, 4, 5), vanilla if x < 500 else berry)
    ball((x, y-10, 26), (5, 3, 5), honey)

# Six shallow treads. The sixth is flush with the transfer platform.
for x, y, z in [(344, 4, 157), (344, 74, 157), (399, 4, 157), (399, 74, 157),
                (214, 15, 76), (554, 17.5, 84), (683, -4, 12)]:
    rod((x, y, 0), (x, y, z), 8, pool)
    rod((x, y, 0), (x, y, 10), 12, mint)
block((370, 39, 151), (86, 96, 15), pool, 5)
block((370, 39, 161), (84, 92, 8), honey, 3)
for i in range(1, 6):
    x, y, z = step(i)
    block((x, y, z-5), (46, 88, 10), apricot if i % 2 else honey, 4)
for side in (-1, 1):
    near_side = side < 0
    edge = side*42
    rod((93, -6+edge, 6), (346, 39+edge, 149), 6, pool, near_side)
    # The handrail runs along the outside of the steps, clear of each sole.
    for i in (1, 3, 6):
        x, y, z = step(i)
        rod((x, y+edge, z-9), (x, y+edge, z+83), 4.5, pool, near_side)
        ball((x, y+edge, z+83), (6, 6, 6), mint, near_side)
        ball((x, y+edge-4, z+83), (3, 3, 3), vanilla, near_side)
    rod((122, -1+edge, 113), (352, 39+edge, 248), 5, mint, near_side)
    rod((352, 39+edge, 248), (396, 39+edge, 248), 5, mint, near_side)
    rod((396, 39+edge, 248), (396, 39+edge, 159), 5, mint, near_side)
    ball((396, 39+edge, 248), (6, 6, 6), mint, near_side)

chute(0, 74, -9, 0, honey)
for side in (1, -1):
    front = side < 0
    chute(side*37, 10, -10, 13, melon, front)
    chute(side*37, 11, 10, 16, apricot, front)
    for t in (.04, .96):
        x, y, z = path(t)
        ball((x, y+side*42, z+1), (4, 2, 4), vanilla, front)
for n in range(5):
    x, y, z = path(.18 + n*.16)
    y -= 43
    verts = [point(x, y, z)]
    for j in range(10):
        a = pi*j/5
        radius = 7 if j % 2 == 0 else 3.3
        verts.append(point(x+radius*sin(a), y, z+radius*cos(a)))
    mesh = bpy.data.meshes.new('Star')
    mesh.from_pydata(verts, [], [(0, j+1, (j+1) % 10+1) for j in range(10)])
    star = bpy.data.objects.new('Star', mesh)
    scene.collection.objects.link(star)
    finish(star, vanilla, front=True)

# Keep indirect illumination and cast shadows in both passes.
for name, foreground in [('track',False),('rail',True)]:
    for obj in scene.objects:
        if obj.type=='MESH':
            obj.is_holdout = foreground and obj not in near
    scene.render.filepath=str(Path('play',name+'.png').resolve())
    bpy.ops.render.render(write_still=True)


# Individual moving props share the camera angle, materials and light rig.
# Each origin is the contact plane, in stage pixels from the top of the PNG.
def prop(w, h, origin):
    for obj in list(scene.objects):
        if obj.type == 'MESH':
            bpy.data.objects.remove(obj, do_unlink=True)
    near.clear()
    scene.render.resolution_x, scene.render.resolution_y = 2*w, 2*h
    cam.data.ortho_scale = w/100
    cam.location.z = .4*20 + (origin-h/2)/(100*sqrt(.84))


def render(name):
    scene.render.filepath = str(Path('play', name+'.png').resolve())
    bpy.ops.render.render(write_still=True)


prop(360, 160, 48)
frost = paint('Pale blue', (.66, .86, 1), .64)
cloud = paint('Sunlit cloud', (.77, .90, 1), .76)
# A broad, gently crowned cushion under both soles. Smaller billows
# sit behind the feet and below the front edge, leaving the top clear.
ball((432, 0, -41), (163, 86, 45), cloud)
for i in range(-2, 3):
    x = 432 + 59*i
    radius = 48 - i*i*3
    ball((x, 36, -14-6*i*i), (radius, 43, 43), cloud)
    ball((x, -55, -49+3*i*i), (radius, 42, 36), cloud)
for side in (-1, 1):
    ball((432+side*141, 1, -31), (37, 42, 30), cloud)
ball((432, 0, -27), (148, 89, 28), cloud)
# Fuse the billows into a single soft surface without hard intersection seams.
bpy.ops.object.select_all(action='DESELECT')
for obj in scene.objects:
    obj.select_set(obj.type == 'MESH')
bpy.ops.object.join()
puff = bpy.context.object
bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
puff.data.remesh_voxel_size = .018
bpy.ops.object.voxel_remesh()
smooth = puff.modifiers.new('Soften', 'SMOOTH')
smooth.factor, smooth.iterations = .84, 15
bpy.ops.object.shade_smooth()
render('cumulus')

prop(152, 48, 20)
block((432, 0, -5), (136, 56, 13), pool, 6)
block((432, 0, 1), (134, 55, 6), mint, 3)
for side in (-1, 1):
    ball((432+side*55, -28, -5), (4, 2, 4), honey)
render('seat')

prop(464, 94, 47)
ball((432, 0, -9), (225, 78, 24), pool)
ball((432, 0, -3), (225, 78, 23), mint)
ball((432, 0, 1), (220, 73, 21), frost)
render('cushion')

prop(864, 576, 435)
# Projected trampoline ring. The live membrane and its contact shadow
# are drawn between the rear arc and the near padded edge.
for x, y in [(-236, 72), (236, 72), (-236, -72), (236, -72), (-110, -115), (110, -115)]:
    rod((432+x, y, -5), (432+1.06*x, y, -83), 11, pool)
    rod((432+1.06*x, y, -74), (432+1.06*x, y, -86), 15, mint)
for z, tube, mat in [(-16, 25, pool), (0, 23, mint), (5, 19, honey)]:
    bpy.ops.mesh.primitive_torus_add(major_radius=2.91, minor_radius=tube/100,
                                     major_segments=144, minor_segments=28,
                                     location=point(432, 0, z))
    ring = bpy.context.object
    ring.scale.y = .46
    finish(ring, mat)
ball((432, 0, -6), (283, 132, 6), pool)
render('trampoline')

prop(864, 176, 84)
sand = paint('Fine sand', (.98, .65, .27), .86)
dune = paint('Damp sand', (.81, .42, .16), .78)
ball((432, 0, -15), (383, 158, 19), dune)
ball((432, 0, -9), (380, 156, 19), sand)
for j in range(11):
    x = (j-5)*70
    y = -108 + .00082*x*x
    ball((432+x, y, -13), (55, 51, 18), dune)
    ball((432+x, y, -8), (53, 47, 19), sand)
render('beach')

prop(168, 72, 38)
ball((432, 0, -4), (80, 54, 18), pool)
ball((432, 0, 0), (80, 55, 20), vanilla)
render('pillow')
