━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🟢 EVENTO: Cuando registra un intento exitoso
   Tipo: User Interaction / Backend write
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Disparado por: clic en el botón verde "Intento Exitoso"
               (step 'esquema3x3', solo si canManage)

Precondición: step === 'esquema3x3' Y canManage === true

INPUT: {
  icode:  reporte abierto en el modal
}


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FRONTEND — gestion-reporte-modal.js
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━


PASO 1 — Llamar al backend

  saving = true
  POST /api/v1/victim-contacts/{icode}/intento
  body: { result: 'exitoso' }


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  BACKEND — POST /api/v1/victim-contacts/:icode/intento
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━


PASO 2 — Validar precondiciones

  Idéntico a M-05 PASO 2 (reporte existe, no cerrado, canManage).


PASO 3 — Insertar el intento

  INSERT INTO victim_contact_attempt (...)
  VALUES (gen_random_uuid(), :icode, 'exitoso', <ahora en UTC>, sesión.userICode, <ahora en UTC>)

  // Un intento exitoso NO se cuenta para intentosHoy/diasCompletos del
  // esquema 3x3 (esos contadores son exclusivamente de intentos 'fallido') —
  // una vez hay contacto, el esquema 3x3 deja de ser relevante.
  //
  // Por qué se persiste (no es solo bitácora): si el agente cierra el modal
  // antes de completar la decisión post-contacto (M-08/M-09), reabrir el
  // reporte necesita saber que ya hubo contacto para aterrizar en
  // step='postContacto' — ver flow-M01 PASO 7. Sin esta fila, el modal no
  // tendría cómo distinguir "nunca contactó" de "contactó pero no terminó
  // de decidir", y el agente podría terminar cerrando por "no contacto" un
  // reporte donde sí hubo contacto.


PASO 4 — Responder

  { ok: true, intentosHoy, diasCompletos, quotaReached, agentName }   // mismo handler que M-05; el cliente solo usa agentName

  → FIN EJECUCIÓN BACKEND ✓


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FRONTEND — transición automática
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━


PASO 5 — Abrir Registro V3, o pasar a post-contacto si el tipo no convierte

  intentos.push({ date: ahora (ISO), result: 'exitoso', agentName: response.agentName })
  historyVersion++

  SI reportTypeCode ∈ {v, r, fm}:
    saving sigue en true
    POST /api/v1/victim-cases-v3/desde-reporte/{icode}     // el mismo de M-10
    SI 200 con redirect, o 409 con caseIcode:
      navegar a /salvia/registro-v3?caso=<caseIcode>
      // el 409 no crea otro caso: abre el borrador que ya existía
    SI otro error:
      actionError = mensaje
      step = 'postContacto'     // queda «Registro de caso» para reintentar
      saving = false
  SI NO (Hombre, o reporte sin tipo V2):
    saving = false
    esperar 400ms
    step = 'postContacto'
    pendingClose = ''

  → FIN EJECUCIÓN ✓


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
⚠️  GAPS — Información pendiente
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

| Variable / decisión                                                              | Paso afectado |
|------------------------------------------------------------------------------------|---------------|
| ¿Un intento exitoso registrado por error se puede "deshacer" (volver a esquema3x3)? El mockup no lo contempla — es unidireccional. | PASO 5 — se asume que no, consistente con el mockup |

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🆕 CAMBIOS DE WP-1 T6 (2026-11-02) — intento exitoso
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
PASO 4 (repositorio.InsertAttempt) corre en UNA transacción con el reporte bloqueado: INSERT del intento y el hito «Contacto logrado» («Contacto logrado el {fecha} {hora}.»). Todo intento exitoso genera este mismo evento (no hay un tipo aparte para un segundo exitoso). Si el evento falla se revierte el intento (500). Frontend: historyVersion++.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🆕 CAMBIOS — intento exitoso abre Registro V3
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
PASO 5: Víctima, Tercero y Familiar no se quedan en `postContacto`. Tras guardar el intento se crea el borrador (si no existe) y se abre Registro V3. Hombre sigue el retardo de 400 ms y el aviso de que no hay proceso de atención. Si la conversión falla, el modal cae en `postContacto` con el error y el botón «Registro de caso». Reabrir un reporte cuyo caso sigue en `bo` o `in` aterriza en `borradorIniciado` (M-01): ahí siguen «Ir al borrador del caso», «Cierre por no competencia» y «Cierre por decisión de la persona».
