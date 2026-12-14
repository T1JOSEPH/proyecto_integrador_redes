"use strict";
const $ = q => document.querySelector(q);
const panel = $("section"), nav = $("nav"), aviso = $("#aviso");
const nombres = {
 login:"Iniciar sesión", usuarios:"Consultar usuarios", nueva:"Crear conversación",
 chats:"Consultar conversaciones", leer:"Recibir mensajes", enviar:"Enviar mensaje",
 alta:"Registrar usuario", editar:"Modificar usuario", baja:"Desactivar usuario", salir:"Cerrar sesión"
};
let sesion, actual, ocupado=false;
fetch("/equipo").then(r=>r.json()).then(host=>$("#equipo").textContent="Cliente · "+host.cliente+"\nServidor · "+host.servidor);
function informar(texto,error=false){
 aviso.className=error?"error":"";
 aviso.textContent=(error?"Error · ":"")+texto;
}
function elemento(tipo,texto,padre=panel){
 const x=document.createElement(tipo);
 x.textContent=texto;
 padre.append(x);
 return x;
}
function boton(padre,pagina,id,etiqueta=nombres[pagina]){
 const b=elemento("button",etiqueta,padre);
 b.type="button";
 b.onclick=()=>ejecutar(()=>abrir(pagina,id));
 return b;
}
async function ejecutar(tarea){
 if(ocupado)return;
 ocupado=true;
 informar("");
 panel.setAttribute("aria-busy","true");
 try{await tarea()}catch(e){
   informar(e.message,true);
   aviso.scrollIntoView({block:"nearest"});
 }finally{ocupado=false;panel.removeAttribute("aria-busy")}
}
async function api(ruta,datos,metodo=datos?"POST":"GET"){
 const headers={"Content-Type":"application/json"};
 if(sesion)headers.Authorization="Bearer "+sesion.token;
 let r;
 try{r=await fetch("/api/"+ruta,{method:metodo,headers,body:JSON.stringify(datos)})}
 catch{throw Error("El cliente local no responde. Comprueba que siga abierto.")}
 const resultado=await r.json().catch(()=>null);
 if(r.status===401){
   if(ruta==="login")throw Error("Usuario o contraseña incorrectos.");
   sesion=null;
   await abrir("login");
   throw Error("Sesión vencida. Inicia sesión nuevamente.");
 }
 if(r.status===503)throw Error("FastAPI no responde. Inténtalo de nuevo en unos segundos.");
 if(!r.ok)throw Error(resultado?.error||"No se pudo completar la operación.");
 return resultado;
}
function pantalla(pagina){
 actual=pagina;
 const admin=sesion?.rol==="administrador";
 const opciones=admin?["usuarios","alta","editar","baja","salir"]:["chats","nueva","leer","enviar","usuarios","salir"];
 $("#perfil").textContent=sesion?sesion.usuarioID+" · "+sesion.rol:"Mensajería interna";
 $("#tipo").textContent=!sesion?"ACCESO AL EQUIPO":admin?"ADMINISTRACIÓN":"MENSAJERÍA";
 nav.replaceChildren();
 if(sesion)for(const op of opciones){
   const b=boton(nav,op);
   if(op===pagina)b.setAttribute("aria-current","page");
 }
 panel.replaceChildren();
 document.title=nombres[pagina]+" · ConectaPyme";
 $("#titulo").textContent=nombres[pagina];
 $("#titulo").focus();
}
function formulario(campos,accion){
 const f=elemento("form","");
 f.oninput=()=>informar("");
 elemento("div","* Campo obligatorio",f);
 for(const [nombre,titulo,tipo="text",opciones,opcional=false] of campos){
   const l=elemento("label",titulo+(opcional?" (opcional)":" *"),f);
   const x=elemento(tipo==="select"||tipo==="textarea"?tipo:"input","",l);
   if(x.tagName==="INPUT")x.type=tipo;
   x.name=nombre;
   x.required=!opcional;
   if(tipo==="password")x.autocomplete=actual==="login"?"current-password":"new-password";
   if(nombre==="usuario")x.autocomplete="username";
   if(tipo==="select"){
     x.add(new Option(opcional?"Sin cambios":"Selecciona una opción",""));
     for(const [v,t] of opciones)x.add(new Option(t,v));
   }
 }
 const enviar=elemento("button",nombres[actual],f);
 f.onsubmit=e=>{
   e.preventDefault();
   ejecutar(async()=>{
     const datos={};
     for(const [k,v] of new FormData(f)){
       if(!v.trim()&&f.elements[k].required){f.elements[k].focus();throw Error("Completa el campo obligatorio sin dejarlo en blanco.")}
       if(v.trim())datos[k]=k==="password"?v:v.trim();
     }
     enviar.disabled=true;
     try{await accion(datos)}finally{enviar.disabled=false}
   });
 };
 return f;
}
const otro=c=>c.participantes.filter(p=>p!==sesion.usuarioID).join(", ");
async function abrir(p,id){
 if(p==="salir"){
   try{await api("logout",{})}
   catch(e){throw Error("Sesión local cerrada. No se confirmó el cierre remoto. "+e.message)}
   finally{sesion=null;await abrir("login")}
   informar("Sesión cerrada correctamente.");
   return;
 }
 pantalla(p);
 const usuario=["usuario","Usuario"], clave=["password","Contraseña","password"];
 if(p==="login"){
   formulario([usuario,clave],async datos=>{
     sesion=await api("login",datos);
     await abrir(sesion.rol==="administrador"?"usuarios":"chats");
     informar("Sesión iniciada correctamente.");
   });
   return;
 }
 const admin=sesion.rol==="administrador";
 const gente=["usuarios","nueva","editar","baja"].includes(p)?await api("usuarios")||[]:[];
 const contactos=gente.filter(u=>u.activo&&u.id!==sesion.usuarioID&&u.rol==="empleado");
 if(p==="usuarios"){
   for(const u of gente){
     const a=elemento("article","");
     elemento("strong",u.nombre+" · "+u.id,a);
     elemento("p",[u.rol,u.activo?"Activo":"Inactivo",u.correo].filter(Boolean).join(" · "),a);
     if(admin){
       boton(a,"editar",u.id);
       if(u.activo&&u.id!==sesion.usuarioID)boton(a,"baja",u.id);
     }else if(contactos.includes(u))boton(a,"nueva",u.id);
   }
   return;
 }
 if(p==="nueva"){
   if(!contactos.length){elemento("p","No hay otros empleados activos disponibles.");return}
   const f=formulario([["con","Empleado","select",contactos.map(u=>[u.id,u.nombre+" · "+u.id])]],async datos=>{
     const c=await api("conversaciones",datos);
     await abrir("enviar",c.id);
     informar("Conversación disponible.");
   });
   f.elements.con.value=id||"";
   return;
 }
 if(["chats","leer","enviar"].includes(p)){
   const lista=await api("conversaciones")||[];
   if(!lista.length){
     elemento("p","Aún no tienes conversaciones. Elige un compañero para comenzar.");
     boton(panel,"nueva");return;
   }
   if(p==="chats"){
     for(const c of lista){
       const a=elemento("article","");
       elemento("strong",otro(c),a);
       elemento("time","Desde "+new Date(c.fechaCreacion).toLocaleDateString("es-EC"),a);
       boton(a,"leer",c.id);boton(a,"enviar",c.id);
     }
     return;
   }
   const selector=["chat","Conversación","select",lista.map(c=>[c.id,otro(c)])];
   const ruta=chat=>"conversaciones/"+encodeURIComponent(chat)+"/mensajes";
   if(p==="enviar"){
     const f=formulario([selector,["contenido","Mensaje (máximo 1000 caracteres)","textarea"]],async d=>{
       await api(ruta(d.chat),{contenido:d.contenido});
       f.elements.contenido.value="";
       await abrir("leer",d.chat);
       informar("Mensaje enviado.");
     });
     f.elements.chat.value=id||"";
   }else{
     const f=formulario([selector],d=>abrir("leer",d.chat));
     if(id){
       f.elements.chat.value=id;
       const mensajes=await api(ruta(id))||[];
       if(!mensajes.length)elemento("p","Todavía no hay mensajes.");
       for(const m of mensajes){
         const a=elemento("article","");
         a.className="burbuja"+(m.emisorID===sesion.usuarioID?" propio":"");
         elemento("strong",m.emisorID,a);
         elemento("p",m.contenido,a);
         elemento("time",new Date(m.fecha).toLocaleString("es-EC"),a);
       }
       boton(panel,"enviar",id);
     }
   }
   return;
 }
 const editar=p==="editar";
 const cuentas=gente.filter(u=>editar||u.activo&&u.id!==sesion.usuarioID);
 const cuenta=["id","Cuenta","select",cuentas.map(u=>[u.id,u.nombre+" · "+u.id])];
 if(p==="baja"){
   elemento("p","La cuenta seleccionada perderá el acceso. Confirma antes de continuar.");
   const f=formulario([cuenta,["confirmar","Confirmación","select",[["si","Sí, desactivar esta cuenta"]]]],async d=>{
     await api("usuarios/"+encodeURIComponent(d.id)+"/desactivar",{});
     await abrir("usuarios");informar("Usuario desactivado.");
   });
   f.elements.id.value=id||"";
   return;
 }
 const campos=[editar?cuenta:usuario,["nombre","Nombre completo"],["correo","Correo","email"],
 ["rol","Rol","select",[["empleado","Empleado"],["administrador","Administrador"]]],
 ["password","Contraseña (mínimo 8 caracteres, letras y números)","password",null,editar]];
 const f=formulario(campos,async d=>{
   const destino=editar?"usuarios/"+encodeURIComponent(d.id):"usuarios";
   delete d.id;
   await api(destino,d,editar?"PATCH":"POST");
   await abrir("usuarios");informar(editar?"Usuario actualizado.":"Usuario registrado.");
 });
 if(editar){
   f.elements.id.onchange=()=>{
     const u=gente.find(u=>u.id===f.elements.id.value);
     for(const k of ["nombre","correo","rol"])f.elements[k].value=u?.[k]||"";
     f.elements.password.value="";
   };
   f.elements.id.value=id||"";
   f.elements.id.onchange();
 }
}
abrir("login");

