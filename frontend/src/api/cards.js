import { client } from "./client";

export const getCards = (columnId) => client.get(`/card/${columnId}`).then((r) => r.data)
export const createCard = (name) => client.post('/card/', { name }).then((r) => r.data)
export const updateCard = (id, name) => client.put('/card/', { id, name }).then((r) => r.data)
export const deleteCard = (id) => client.delete('/card/', { data: { id } })