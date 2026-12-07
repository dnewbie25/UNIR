# Libreria de Imagenes de la NASA
 
La documentación en Inglés puede encontrarse en https://api.nasa.gov/

La API recibe peticiones GET a la siguiente URL: ```https://images-api.nasa.gov```

Dicha URL posee 4 endpoints, de los cuales solo usaré el primero:

|Endpoint|Description|
|-----|-----|
|GET /search?q={q}|Búsqueda por palabra clave|
|GET /asset/{nasa_id}|Obtener un archivo según el manifest|
|GET /metadata/{nasa_id}|Obtener archivos según metadata|
|GET /captions/{nasa_id}|Recuperar la ubicación de los subtítulos de un archivo de vídeo|

Me enfocaré solo en la primera opción ```GET /search?q={q}```

Este endpoint devuelve un JSON con diferentes listas de imágenes según la palabra clave, por ejemplo si se usa

```GET https://images-api.nasa.gov/search?q=galaxy```

Se obtienen varias listas de colecciones JSON con este formato, donde se da una breve introducción de la galaxia y la fecha de las imágenes. En este caso, de la galaxia de Andrómeda:

```json

{
  "collection": {
    "version": "1.1",
    "href": "http://images-api.nasa.gov/search?q=galaxy",
    "items": [
      {
        "href": "https://images-assets.nasa.gov/image/PIA04921/collection.json",
        "data": [
          {
            "center": "JPL",
            "date_created": "2003-12-10T22:41:32Z",
            "description": "This image is from NASA Galaxy Evolution Explorer is an observation of the large galaxy in Andromeda, Messier 31. The Andromeda galaxy is the most massive in the local group of galaxies that includes our Milky Way.",
            "description_508": "This image is from NASA Galaxy Evolution Explorer is an observation of the large galaxy in Andromeda, Messier 31. The Andromeda galaxy is the most massive in the local group of galaxies that includes our Milky Way.",
            "keywords": [
              "Galaxy Evolution Explorer GALEX"
            ],
            "media_type": "image",
            "nasa_id": "PIA04921",
            "secondary_creator": "NASA/JPL/California Institute of Technology",
            "title": "Andromeda Galaxy"
          }
        ],
        "links": [
          {
            "href": "https://images-assets.nasa.gov/image/PIA04921/PIA04921~medium.jpg",
            "rel": "alternate",
            "render": "image",
            "width": 1280,
            "size": 193000,
            "height": 1280
          },
          {
            "href": "https://images-assets.nasa.gov/image/PIA04921/PIA04921~small.jpg",
            "rel": "alternate",
            "render": "image",
            "width": 640,
            "size": 50000,
            "height": 640
          },
          {
            "href": "https://images-assets.nasa.gov/image/PIA04921/PIA04921~thumb.jpg",
            "rel": "preview",
            "render": "image",
            "width": 640,
            "size": 50000,
            "height": 640
          },
          {
            "href": "https://images-assets.nasa.gov/image/PIA04921/PIA04921~large.jpg",
            "rel": "alternate",
            "render": "image",
            "width": 1920,
            "size": 415000,
            "height": 1920
          },
          {
            "href": "https://images-assets.nasa.gov/image/PIA04921/PIA04921~orig.jpg",
            "rel": "canonical",
            "render": "image",
            "height": 6200,
            "width": 6200,
            "size": 4099999
          }
        ]
      },
      .
      .
      .
      .
```