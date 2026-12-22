package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Exercise struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	Nombre          string             `bson:"nombre"`
	Descripcion     string             `bson:"descripcion"`
	Categoria       string             `bson:"categoria"`
	GrupoMuscular   string             `bson:"grupo_muscular"`
	NivelDificultad int                `bson:"nivel_dificultad"`
	ImagenVideo     string             `bson:"imagen_video"`
	Instrucciones   string             `bson:"instrucciones"`
	IDUsuario       string             `bson:"id_usuario"`
}
