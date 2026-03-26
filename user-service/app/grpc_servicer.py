import grpc
from sqlalchemy import select

from app.auth import decode_access_token
from app.database import async_session
from app.models import User
from app.proto import user_pb2, user_pb2_grpc


class UserServiceServicer(user_pb2_grpc.UserServiceServicer):

    async def ValidateToken(self, request, context):
        payload = decode_access_token(request.token)
        if payload is None:
            return user_pb2.ValidateTokenResponse(
                valid=False, user_id=0, email="", username=""
            )
        return user_pb2.ValidateTokenResponse(
            valid=True,
            user_id=payload.get("user_id", 0),
            email=payload.get("email", ""),
            username=payload.get("username", ""),
        )

    async def GetUser(self, request, context):
        async with async_session() as session:
            result = await session.execute(
                select(User).where(User.id == request.user_id)
            )
            user = result.scalar_one_or_none()
            if user is None:
                context.set_code(grpc.StatusCode.NOT_FOUND)
                context.set_details(f"User {request.user_id} not found")
                return user_pb2.GetUserResponse()
            return user_pb2.GetUserResponse(
                user_id=user.id,
                email=user.email,
                username=user.username,
                created_at=user.created_at.isoformat() if user.created_at else "",
            )
