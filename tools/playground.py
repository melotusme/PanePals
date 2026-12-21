"""Build the two transparent playground passes with Blender 4.5 (bpy).
Run from the project root. Camera coordinates match play/slide.go.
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


def chute(offset, width, low, high, mat, front=False):
    vertices, faces = [], []
    for i in range(65):
        t = i/64
        u = t*t*(3-2*t)
        x, y, z = 273 + 459*t, 144 - 120*u, 211 - 178*u
        flare = 1+.23*u
        for d, h in [(-1, low), (1, low), (1, high), (-1, high)]:
            vertices.append(point(x, y+offset*flare+width*d/2*(flare if offset==0 else 1), z+h))
        if i:
            for j in range(4):
                a, b = (i-1)*4+j, (i-1)*4+(j+1)%4
                faces.append((a, b, b+4, a+4))
    faces.extend([(3, 2, 1, 0), (256, 257, 258, 259)])
    mesh = bpy.data.meshes.new('Moulded track')
    mesh.from_pydata(vertices, [], faces)
    mesh.update()
    obj = bpy.data.objects.new('Slide', mesh)
    scene.collection.objects.link(obj)
    finish(obj, mat, min(8, width*.45, .45*(high-low)), front)


# Stepping stones, soft turf and small daisies at foot level.
for x, y, w, depth in [(269, 109, 240, 165), (565, 60, 244, 157), (732, 15, 105, 96)]:
    ball((x,y,-10), (w,depth,14), lawn)
for x, y in [(51,80),(316,-23),(565,134),(801,53)]:
    for side in (-1,0,1):
        obj = ball((x+side*11,y,14), (9,7,21-abs(side)*4),leaf)
        obj.rotation_euler.y = side*.72
    for n in range(5):
        a = n*2*pi/5
        ball((x+8*cos(a),y-8,32+8*sin(a)),(6,4,6),vanilla if x<500 else berry)
    ball((x,y-12,32),(6,4,6),honey)

# Platform with a deep rear safety rail, steps, legs and a brass joint.
for x, y, z in [(220,85,203),(220,201,203),(350,145,171),(623,53,43)]:
    rod((x,y,0),(x,y,z),12,pool)
    rod((x,y,0),(x,y,18),17,mint)
block((238,144,198),(104,152,24),pool,9)
block((237,144,208),(98,143,8),honey)
for i in range(6):
    r=i/5
    block((78+121*r,38+106*r,17+183*r),(33,125,13),apricot if i%2 else honey,5)
for side in (-1,1):
    y=144+side*66
    rod((63,38+side*66,8),(209,y,203),11,pool,side<0)
    rod((207,y,191),(207,y,271),10,mint,side<0)
    rod((207,y,271),(271,y,271),10,mint,side<0)
    rod((271,y,271),(271,y,205),10,mint,side<0)
    for x in (207,271):
        ball((x,y,271),(11,11,11),mint,side<0)
        ball((x,y-9,271),(6,4,6),vanilla,side<0)
    if side==1:
        rod((73,38+side*66,35),(207,y,270),8,mint)
        rod((73,38+side*66,14),(73,38+side*66,35),8,mint)
        ball((73,38+side*66,35),(8,8,8),mint)
chute(0,130,-13,0,honey)
for side in (1,-1):
    front = side<0
    chute(side*64,24,-23,27,melon,front)
    chute(side*64,25,20,31,apricot,front)
    for t in (.045,.17,.84,.96):
        u=t*t*(3-2*t)
        x,y,z=273+459*t,144-120*u+side*(64*(1+.23*u)+12),218-178*u
        ball((x,y,z),(8,4,8),vanilla,front)
        ball((x,y+side*3,z),(4,2,4),apricot,front)

# Paint a series of inlaid stars on the outer panel.
for n in range(5):
    u = .31 + n*.096
    r = u*u*(3-2*u)
    x,y,z = 273+459*u, 144-120*r-64*(1+.23*r)-13, 214-178*r
    verts = [point(x,y-2,z)]
    for j in range(10):
        a=pi*j/5
        radius=14 if j%2==0 else 6.4
        verts.append(point(x+radius*sin(a),y-.65*radius*sin(a),z+radius*cos(a)))
    mesh=bpy.data.meshes.new('Star')
    mesh.from_pydata(verts,[],[(0,(j+1)%10+1,j+1) for j in range(10)])
    star=bpy.data.objects.new('Star',mesh)
    scene.collection.objects.link(star)
    finish(star,vanilla,front=True)

# Keep indirect illumination and cast shadows in both passes.
for name, foreground in [('track',False),('rail',True)]:
    for obj in scene.objects:
        if obj.type=='MESH':
            obj.is_holdout = foreground and obj not in near
    scene.render.filepath=str(Path('play',name+'.png').resolve())
    bpy.ops.render.render(write_still=True)
