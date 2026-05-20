import type {
  APIResponse,
  FileItem,
  FolderItem,
  FolderContents,
  TrashItem,
} from "@/types/api";
import { api, apiCall, apiCallFull } from "./client";

// =============================================================================
// Folders
// =============================================================================

export const folderApi = {
  create: (name: string, parentId: string | null) =>
    apiCall<FolderItem>({
      url: "/folders/",
      method: "POST",
      data: { name, parent_id: parentId },
    }),

  // Get root or specific folder contents
  getContents: async (folderId: string | null): Promise<FolderContents> => {
    const url = folderId ? `/folders/${folderId}` : "/folders/";
    const resp = await api.get<APIResponse<FolderContents>>(url);
    return resp.data.data!;
  },

  rename: (folderId: string, name: string) =>
    apiCall<FolderItem>({ url: `/folders/${folderId}`, method: "PATCH", data: { name } }),

  move: (folderId: string, parentId: string | null) =>
    apiCall<FolderItem>({ url: `/folders/${folderId}/move`, method: "POST", data: { parent_id: parentId } }),

  delete: (folderId: string) =>
    api.delete(`/folders/${folderId}`),
};

// =============================================================================
// Files
// =============================================================================

export const fileApi = {
  upload: (file: File, folderId: string | null, onProgress?: (pct: number) => void) => {
    const formData = new FormData();
    formData.append("file", file);
    if (folderId) formData.append("folder_id", folderId);

    return api.post<APIResponse<FileItem>>("/files/upload", formData, {
      headers: { "Content-Type": "multipart/form-data" },
      onUploadProgress: (e) => {
        if (onProgress && e.total) {
          onProgress(Math.round((e.loaded * 100) / e.total));
        }
      },
    });
  },

  list: async (folderId: string | null, page = 1, perPage = 20) => {
    const params = new URLSearchParams({
      page: String(page),
      per_page: String(perPage),
    });
    if (folderId) params.set("folder_id", folderId);
    return apiCallFull<FileItem[]>({ url: `/files/?${params}`, method: "GET" });
  },

  get: (fileId: string) =>
    apiCall<FileItem>({ url: `/files/${fileId}`, method: "GET" }),

  rename: (fileId: string, filename: string) =>
    apiCall<FileItem>({ url: `/files/${fileId}`, method: "PATCH", data: { filename } }),

  move: (fileId: string, folderId: string | null) =>
    apiCall<FileItem>({ url: `/files/${fileId}/move`, method: "POST", data: { folder_id: folderId } }),

  copy: (fileId: string, folderId: string | null, newFilename?: string) =>
    apiCall<FileItem>({
      url: `/files/${fileId}/copy`,
      method: "POST",
      data: { folder_id: folderId, new_filename: newFilename },
    }),

  delete: (fileId: string) => api.delete(`/files/${fileId}`),

  bulkDelete: (fileIds: string[]) =>
    api.post("/files/bulk", { action: "delete", file_ids: fileIds }),

  bulkMove: (fileIds: string[], folderId: string | null) =>
    api.post("/files/bulk", {
      action: "move",
      file_ids: fileIds,
      folder_id: folderId,
    }),

  // URLs (untuk img/video src atau download anchor)
  downloadUrl: (fileId: string, token: string) =>
    `${process.env.NEXT_PUBLIC_API_URL}/files/${fileId}/download?_t=${encodeURIComponent(token)}`,

  // Better: use blob download dengan Authorization header
  download: async (fileId: string, filename: string) => {
    const resp = await api.get(`/files/${fileId}/download`, { responseType: "blob" });
    const url = URL.createObjectURL(resp.data);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  },

  thumbnailUrl: (fileId: string) =>
    `${process.env.NEXT_PUBLIC_API_URL}/files/${fileId}/thumbnail`,
};

// =============================================================================
// Search
// =============================================================================

export interface SearchParams {
  q?: string;
  type?: "image" | "video" | "audio" | "text" | "document" | "archive";
  folder_id?: string;
  date_from?: string;
  date_to?: string;
  size_min?: number;
  size_max?: number;
  page?: number;
  per_page?: number;
}

export const searchApi = {
  search: async (params: SearchParams) => {
    const sp = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== "") sp.set(k, String(v));
    });
    return apiCallFull<FileItem[]>({ url: `/search?${sp}`, method: "GET" });
  },
};

// =============================================================================
// Trash
// =============================================================================

export const trashApi = {
  list: (page = 1, perPage = 20) =>
    apiCallFull<TrashItem[]>({
      url: `/trash/?page=${page}&per_page=${perPage}`,
      method: "GET",
    }),

  restore: (id: string) =>
    apiCall<FileItem>({ url: `/trash/${id}/restore`, method: "POST" }),

  permanentDelete: (id: string) => api.delete(`/trash/${id}`),

  empty: () => api.delete("/trash/"),
};
