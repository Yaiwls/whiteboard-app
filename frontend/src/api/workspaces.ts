import apiClient from './client';
import type {
  WorkspaceDTO,
  WorkspaceMember,
  CreateWorkspaceRequest,
  UpdateWorkspaceRequest,
  AddWorkspaceMemberRequest,
  UpdateMemberRoleRequest,
  CreateInvitationRequest,
  InvitationDTO,
} from '@/types';

export const workspacesApi = {
  list: () =>
    apiClient.get<WorkspaceDTO[]>('/workspaces'),

  get: (id: string) =>
    apiClient.get<WorkspaceDTO>(`/workspaces/${id}`),

  create: (data: CreateWorkspaceRequest) =>
    apiClient.post<WorkspaceDTO>('/workspaces', data),

  update: (id: string, data: UpdateWorkspaceRequest) =>
    apiClient.patch<WorkspaceDTO>(`/workspaces/${id}`, data),

  delete: (id: string) =>
    apiClient.delete(`/workspaces/${id}`),

  addMember: (workspaceId: string, data: AddWorkspaceMemberRequest) =>
    apiClient.post(`/workspaces/${workspaceId}/members`, data),

  listMembers: (workspaceId: string) =>
    apiClient.get<WorkspaceMember[]>(`/workspaces/${workspaceId}/members`),

  updateMemberRole: (workspaceId: string, memberId: string, data: UpdateMemberRoleRequest) =>
    apiClient.patch(`/workspaces/${workspaceId}/members/${memberId}`, data),

  removeMember: (workspaceId: string, memberId: string) =>
    apiClient.delete(`/workspaces/${workspaceId}/members/${memberId}`),

  invite: (workspaceId: string, data: CreateInvitationRequest) =>
    apiClient.post<InvitationDTO>(`/workspaces/${workspaceId}/invite`, data),

  acceptInvitation: (workspaceId: string, token: string) =>
    apiClient.post(`/workspaces/${workspaceId}/invite/accept`, { token }),
};
